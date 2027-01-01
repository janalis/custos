// Package fixing applies quick-fix text edits, iterating until no fix applies.
package fixing

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// Analyzer supplies findings for a parsed source file.
type Analyzer interface {
	Analyze(*syntax.File) []diagnostic.Finding
}

// MaxIterations bounds the re-analyze/re-fix loop.
const MaxIterations = 10

// Apply applies edits to src. Edits overlapping an earlier (by position,
// then by input order) edit are dropped; the number applied is returned.
func Apply(src []byte, edits []diagnostic.TextEdit) ([]byte, int) {
	if len(edits) == 0 {
		return src, 0
	}
	idx := make([]int, len(edits))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		ea, eb := edits[idx[a]], edits[idx[b]]
		if ea.Span.Start != eb.Span.Start {
			return ea.Span.Start < eb.Span.Start
		}
		return ea.Span.End < eb.Span.End
	})
	out := make([]byte, 0, len(src))
	pos := uint32(0)
	applied := 0
	for _, i := range idx {
		e := edits[i]
		if e.Span.Start < pos || e.Span.End > uint32(len(src)) || e.Span.End < e.Span.Start {
			continue // overlaps a previous edit or invalid
		}
		out = append(out, src[pos:e.Span.Start]...)
		out = append(out, e.NewText...)
		pos = e.Span.End
		applied++
	}
	out = append(out, src[pos:]...)
	return out, applied
}

// Options control FixSource.
type Options struct {
	// AllowRisky enables fixes with explicitly documented behavioral assumptions.
	AllowRisky bool
	Parse      syntax.Options
	// Filter selects which findings to fix (nil = all fixable findings).
	Filter func(diagnostic.Finding) bool
	// Hidden reports which findings of one analysis of src to leave
	// alone, as a baseline hides them (nil: none). It sees every finding
	// of each iteration, since a baseline consumes its entries in order.
	Hidden func(src []byte, findings []diagnostic.Finding) []bool
	// SinglePass applies the fixes of the first analysis only (IDE
	// "apply all quick-fixes" semantics, used by conformance tests).
	SinglePass bool
}

// Result of fixing one source.
type Result struct {
	Source     []byte
	Applied    int // total edits applied over all iterations
	Iterations int
	// Broken reports that the source given did not parse: fixes that the
	// unread code would have had are missing.
	Broken bool
}

// FixSource repeatedly analyses src and applies the first fix of every
// fixable finding (one fix per finding, non-overlapping) until nothing
// changes or MaxIterations is reached. A fix applies whole or not at all:
// one whose edits leave the source or overlap each other is skipped, and an
// iteration whose result has more syntax errors than its input is undone
// and ends the loop. Fixes that would make the source require a newer PHP
// version than both the target and the input are left out (see
// WithinVersion).
func FixSource(e Analyzer, path string, src []byte, opt Options) Result {
	return FixSourceContext(context.Background(), e, path, src, opt)
}

// FixSourceContext is FixSource stopping between iterations once ctx is
// done.
func FixSourceContext(ctx context.Context, e Analyzer, path string, src []byte, opt Options) Result {
	f := syntax.ParseBest(path, src, opt.Parse)
	res := Result{Source: src, Broken: len(f.Errors) > 0}
	// Fixes left out for needing a newer PHP version, so that the fixes
	// they overlapped get their turn.
	tooNew := map[fixKey]bool{}
	// Fixes of findings the baseline hid in the first analysis, counted:
	// a baseline entry matches its line's text, which fixing another
	// finding on that line changes, so later analyses would show them.
	var wasHidden map[fixKey]int
	for res.Iterations < MaxIterations && ctx.Err() == nil {
		var edits []diagnostic.TextEdit
		var groups []fixGroup
		findings := e.Analyze(f)
		var hidden []bool
		if opt.Hidden != nil {
			hidden = opt.Hidden(res.Source, findings)
		}
		first := wasHidden == nil
		if first {
			wasHidden = map[fixKey]int{}
		}
		left := maps.Clone(wasHidden)
		for i, fd := range findings {
			if len(fd.Fixes) == 0 {
				continue
			}
			key := keyOf(fd, res.Source)
			if hidden != nil && hidden[i] {
				if first {
					wasHidden[key]++
				}
				continue
			}
			if left[key] > 0 {
				left[key]--
				continue
			}
			if (!opt.AllowRisky && fd.Fixes[0].Risky) || (opt.Filter != nil && !opt.Filter(fd)) || tooNew[key] {
				continue
			}
			// All edits of one fix must apply together: group them by
			// checking for overlap against already collected edits first.
			fe, ok := Edits(fd.Fixes[0])
			if !ok || !Sound(fe, len(res.Source)) || overlapsAny(fe, edits) {
				continue
			}
			edits = append(edits, fe...)
			groups = append(groups, fixGroup{fe, key})
		}
		if len(edits) == 0 {
			break
		}
		out, n, next := applyParsed(path, res.Source, edits, opt.Parse)
		res.Iterations++
		if had := versionOf(f); !next.ParsesWorse(f) && (tooNewFor(opt.Parse.Version, next, had) || changesOutput(f, next)) {
			// Rare: keep only the fixes that are compatible together.
			left := len(tooNew)
			out, n, next = compatibleEdits(path, res.Source, f, groups, opt.Parse, had, tooNew)
			if n == 0 {
				if len(tooNew) == left {
					break // the next analysis would offer the same fixes
				}
				continue // the next analysis skips the fixes left out
			}
		}
		if next.ParsesWorse(f) {
			break
		}
		res.Applied += n
		res.Source, f = out, next
		if opt.SinglePass {
			break
		}
	}
	return res
}

// fixKey tells a fix from another across iterations, where offsets move:
// its rule, title and the text of its finding.
type fixKey struct{ rule, title, text string }

func keyOf(fd diagnostic.Finding, src []byte) fixKey {
	return fixKey{fd.Rule, fd.Fixes[0].Title, string(src[fd.Span.Start:fd.Span.End])}
}

type fixGroup struct {
	edits []diagnostic.TextEdit
	key   fixKey
}

// Sound reports that the edits of one fix lie within a source of size bytes
// and do not overlap each other, so Apply keeps all of them. Unlike
// overlapsAny, edits that only touch are fine: one fix orders its own.
func Sound(edits []diagnostic.TextEdit, size int) bool {
	for i, x := range edits {
		if x.Span.End < x.Span.Start || x.Span.End > uint32(size) {
			return false
		}
		for _, y := range edits[i+1:] {
			if x.Span.Start < y.Span.End && y.Span.Start < x.Span.End {
				return false
			}
		}
	}
	return true
}

// Edits computes the edits of a fix. Fixes compute them lazily, outside the
// engine's crash isolation: ok is false when the computation panics, and
// the fix is then left out instead of failing the whole request or run.
func Edits(f diagnostic.Fix) (edits []diagnostic.TextEdit, ok bool) {
	defer func() {
		if recover() != nil {
			edits, ok = nil, false
		}
	}()
	return f.Edits(), true
}

func overlapsAny(a, b []diagnostic.TextEdit) bool {
	for _, x := range a {
		for _, y := range b {
			if x.Span.Start < y.Span.End && y.Span.Start < x.Span.End {
				return true
			}
			// An insertion touching another edit (two insertions at the same
			// point, or an insertion at either end of a replacement) is
			// ambiguous: `\` inserted before a call that another fix
			// rewrites would land before the rewritten text. Keep the first;
			// the next iteration re-analyzes the result.
			if (x.Span.Start == x.Span.End && y.Span.Start <= x.Span.Start && x.Span.Start <= y.Span.End) ||
				(y.Span.Start == y.Span.End && x.Span.Start <= y.Span.Start && y.Span.Start <= x.Span.End) {
				return true
			}
		}
	}
	return false
}

// WithinVersion reports whether after, the parsed result of fixing before,
// needs no newer PHP version than both the parse target and before itself:
// a fix must not introduce syntax the project's PHP version lacks, while
// code that already needs a newer version is not made worse. before is
// only parsed when after needs a newer version than the target.
func WithinVersion(path string, before []byte, after *syntax.File, opt syntax.Options) bool {
	return !tooNewFor(opt.Version, after, func() phpversion.Version {
		v, _ := syntax.RequiredVersion(syntax.ParseBest(path, before, opt))
		return v
	})
}

// tooNewFor reports whether after needs a newer PHP version than both
// target and had(), the version the unfixed source needs (only computed
// when after exceeds the target).
func tooNewFor(target phpversion.Version, after *syntax.File, had func() phpversion.Version) bool {
	if target == 0 {
		target = phpversion.Default
	}
	if target >= phpversion.Max {
		return false
	}
	need, _ := syntax.RequiredVersion(after)
	return need > target && need > had()
}

// Errors of CheckOutput.
var (
	ErrUnparsable    = errors.New("fix output is not parsable")
	ErrTooNew        = errors.New("fix output needs a newer PHP version than the project targets")
	ErrChangesOutput = errors.New("fix output changes the text the file prints")
	// ErrInvalidEdit and ErrConflictingEdits: see ValidateEdits.
	ErrInvalidEdit      = errors.New("invalid edit")
	ErrConflictingEdits = errors.New("conflicting edits")
)

// CheckOutput checks after, the parsed result of applying chosen fixes to
// before, as FixSource checks each iteration: it must parse no worse than
// before (compile errors before had may stay), need no newer PHP version
// (see WithinVersion) and print the same inline text (see KeepsOutput).
func CheckOutput(path string, before []byte, after *syntax.File, opt syntax.Options) error {
	switch {
	case len(after.Errors) > 0 && after.ParsesWorse(syntax.ParseBest(path, before, opt)):
		return ErrUnparsable
	case !WithinVersion(path, before, after, opt):
		return ErrTooNew
	case !KeepsOutput(path, before, after, opt):
		return ErrChangesOutput
	}
	return nil
}

// KeepsOutput reports whether after, the parsed result of fixing before,
// prints the same inline text: a fix must not insert code after a close tag,
// where it becomes output. before is only parsed when either may print.
func KeepsOutput(path string, before []byte, after *syntax.File, opt syntax.Options) bool {
	if !mayPrint(before) && !mayPrint(after.Src) {
		return true
	}
	return !changesOutput(syntax.ParseBest(path, before, opt), after)
}

var openTag, closeTag = []byte("<?"), []byte("?>")

// mayPrint reports whether PHP source can hold inline text: after a close
// tag, or before its first open tag. A file without any open tag is not PHP
// (composer.json): rules requesting it rewrite its text on purpose.
func mayPrint(src []byte) bool {
	open := bytes.Index(src, openTag)
	return open >= 0 && (open > 0 || bytes.Contains(src, closeTag))
}

// changesOutput reports whether after prints other inline text than before.
func changesOutput(before, after *syntax.File) bool {
	if !mayPrint(before.Src) && !mayPrint(after.Src) {
		return false
	}
	return inlineOutput(before) != inlineOutput(after)
}

// inlineOutput concatenates the inline text a file prints, in order.
func inlineOutput(f *syntax.File) string {
	var b strings.Builder
	syntax.Inspect(f, func(n syntax.Node) bool {
		if h, ok := n.(*syntax.InlineHTML); ok {
			b.WriteString(h.Raw)
			b.WriteByte(0)
		}
		return true
	})
	return b.String()
}

// versionOf returns RequiredVersion(f), computed once on first call.
func versionOf(f *syntax.File) func() phpversion.Version {
	return sync.OnceValue(func() phpversion.Version {
		v, _ := syntax.RequiredVersion(f)
		return v
	})
}

// compatibleEdits applies to src, in order, each edit group that keeps the
// result within the target version and adds no syntax errors, and returns
// that result, the number of edits applied and its tree. A group too new on
// its own is recorded in tooNew; one only too new combined with the groups
// before it (two edits can form a token together, such as `*` and `*`) is
// left for the next iteration.
func compatibleEdits(path string, src []byte, f *syntax.File, groups []fixGroup, opt syntax.Options, had func() phpversion.Version, tooNew map[fixKey]bool) (out []byte, n int, next *syntax.File) {
	var kept []diagnostic.TextEdit
	out, next = src, f
	for _, g := range groups {
		try := slices.Concat(kept, g.edits)
		o, k, t := applyParsed(path, src, try, opt)
		if t.ParsesWorse(f) {
			continue
		}
		if changesOutput(f, t) {
			// Edits landing after a close tag would be printed: never retry
			// a group that does so on its own.
			if _, _, alone := applyParsed(path, src, g.edits, opt); len(kept) == 0 || changesOutput(f, alone) {
				tooNew[g.key] = true
			}
			continue
		}
		if tooNewFor(opt.Version, t, had) {
			if len(kept) == 0 || tooNewAlone(path, src, g.edits, opt, had) {
				tooNew[g.key] = true
			}
			continue
		}
		kept, out, n, next = try, o, k, t
	}
	return out, n, next
}

// tooNewAlone reports whether edits, applied alone to src, make it need a
// newer PHP version than both the target and had().
func tooNewAlone(path string, src []byte, edits []diagnostic.TextEdit, opt syntax.Options, had func() phpversion.Version) bool {
	_, _, t := applyParsed(path, src, edits, opt)
	return tooNewFor(opt.Version, t, had)
}

// applyParsed applies edits to src and parses the result: the fixed source,
// the number of edits applied and its tree.
func applyParsed(path string, src []byte, edits []diagnostic.TextEdit, opt syntax.Options) ([]byte, int, *syntax.File) {
	out, n := Apply(src, edits)
	return out, n, syntax.ParseBest(path, out, opt)
}

// ValidateEdits reports whether edits, sorted in place by position, fit
// src and leave no doubt about their order: Apply would otherwise skip the
// edits that overlap a previous one, so only part of a fix would apply.
// An insertion touching another edit is a conflict too (see overlapsAny).
func ValidateEdits(src []byte, edits []diagnostic.TextEdit) error {
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].Span.Start != edits[j].Span.Start {
			return edits[i].Span.Start < edits[j].Span.Start
		}
		return edits[i].Span.End < edits[j].Span.End
	})
	for i, e := range edits {
		if e.Span.End < e.Span.Start || int(e.Span.End) > len(src) {
			return ErrInvalidEdit
		}
		if i > 0 {
			prev := edits[i-1]
			if prev.Span.End > e.Span.Start || prev.Span.Start == e.Span.Start || (e.Span.Start == e.Span.End && prev.Span.End == e.Span.Start) {
				return ErrConflictingEdits
			}
		}
	}
	return nil
}
