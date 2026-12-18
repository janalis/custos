package fixing

import (
	"context"
	"errors"
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestApply(t *testing.T) {
	src := []byte("0123456789")
	out, n := Apply(src, []diagnostic.TextEdit{
		{Span: syntax.Span{Start: 8, End: 9}, NewText: "X"},
		{Span: syntax.Span{Start: 1, End: 3}, NewText: "ab"},
		{Span: syntax.Span{Start: 2, End: 4}, NewText: "overlap"}, // dropped
		{Span: syntax.Span{Start: 5, End: 5}, NewText: "+"},
	})
	if string(out) != "0ab34+567X9" || n != 3 {
		t.Fatalf("got %q (%d)", out, n)
	}
}

func TestApplyNoEdits(t *testing.T) {
	src := []byte("abc")
	if out, n := Apply(src, nil); string(out) != "abc" || n != 0 {
		t.Fatalf("got %q (%d)", out, n)
	}
}

// badFixRule offers a fix whose edit lies outside the source: FixSource
// skips it and stops instead of looping.
type badFixRule struct{}

func (badFixRule) ID() string               { return "NestedNotOperators" }
func (badFixRule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KUnary} }
func (badFixRule) Check(ctx *analysis.Context, n syntax.Node) {
	ctx.ReportNode(n, "x", diagnostic.Fix{Title: "bad", Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: syntax.Span{Start: 1 << 20, End: 1 << 20}, NewText: "y"}}
	}})
}

func TestFixSourceInvalidEditStops(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{badFixRule{}}, analysis.Config{})
	if err != nil {
		t.Fatal(err)
	}
	src := []byte("<?php $a = !$b;")
	res := FixSource(e, "x.php", src, Options{})
	if string(res.Source) != string(src) || res.Applied != 0 || res.Iterations != 0 {
		t.Fatalf("got %+v", res)
	}
}

// fixRule reports every unary expression with a fix computed by edits.
type fixRule struct {
	edits func(n syntax.Node) []diagnostic.TextEdit
}

func (fixRule) ID() string               { return "NestedNotOperators" }
func (fixRule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KUnary} }
func (r fixRule) Check(ctx *analysis.Context, n syntax.Node) {
	ctx.ReportNode(n, "x", diagnostic.Fix{Title: "fix", Edits: func() []diagnostic.TextEdit { return r.edits(n) }})
}

func fixWith(t *testing.T, src string, edits func(n syntax.Node) []diagnostic.TextEdit) Result {
	t.Helper()
	return fixWithAt(t, 0, src, edits)
}

func fixWithAt(t *testing.T, v phpversion.Version, src string, edits func(n syntax.Node) []diagnostic.TextEdit) Result {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{fixRule{edits}}, analysis.Config{PHP: v})
	if err != nil {
		t.Fatal(err)
	}
	return FixSource(e, "x.php", []byte(src), Options{Parse: syntax.Options{Version: v}})
}

// coalesceFix rewrites `!$x` as `$x ?? 1` (PHP 7.0) when $x is $b, and as
// `(bool) $x` otherwise.
func coalesceFix(src string) func(n syntax.Node) []diagnostic.TextEdit {
	return func(n syntax.Node) []diagnostic.TextEdit {
		sp := n.Span()
		v := src[sp.Start+1 : sp.End]
		text := "(bool) " + v
		if v == "$b" {
			text = v + " ?? 1"
		}
		return []diagnostic.TextEdit{{Span: sp, NewText: text}}
	}
}

func TestFixSourceKeepsTheTargetVersion(t *testing.T) {
	for _, tc := range []struct {
		v        phpversion.Version
		src, out string
	}{
		// Each fix is checked on its own: the compatible one still applies.
		{phpversion.PHP56, "<?php $a = !$b; $c = !$d;", "<?php $a = !$b; $c = (bool) $d;"},
		{phpversion.PHP56, "<?php $a = !$b;", "<?php $a = !$b;"},
		{phpversion.PHP70, "<?php $a = !$b;", "<?php $a = $b ?? 1;"},
		// Code already needing 7.0 is not made worse by more of the same.
		{phpversion.PHP56, "<?php $x = $y ?? 2; $a = !$b;", "<?php $x = $y ?? 2; $a = $b ?? 1;"},
		{0, "<?php $a = !$b;", "<?php $a = $b ?? 1;"},
		{phpversion.Max, "<?php $a = !$b;", "<?php $a = $b ?? 1;"},
	} {
		res := fixWithAt(t, tc.v, tc.src, coalesceFix(tc.src))
		if string(res.Source) != tc.out {
			t.Errorf("%s at %s: got %q", tc.src, tc.v, res.Source)
		}
	}
}

// TestFixSourceRetriesFixesATooNewFixOverlapped: the fix left out for its
// version no longer blocks the compatible fix it overlapped.
func TestFixSourceRetriesFixesATooNewFixOverlapped(t *testing.T) {
	src := "<?php $a = !!$b;"
	res := fixWithAt(t, phpversion.PHP56, src, func(n syntax.Node) []diagnostic.TextEdit {
		// Spans of later iterations may lie past the original source.
		if n.Span().End > uint32(len(src)) {
			return nil
		}
		text := map[string]string{"!!$b": "$b ?? 1", "!$b": "(bool) $b"}[src[n.Span().Start:n.Span().End]]
		if text == "" {
			return nil
		}
		return []diagnostic.TextEdit{{Span: n.Span(), NewText: text}}
	})
	if string(res.Source) != "<?php $a = !(bool) $b;" {
		t.Fatalf("got %q", res.Source)
	}
}

// TestFixSourceChecksCompatibleFixesTogether: two fixes each fine at 5.3
// alone form `**` (PHP 5.6) together, so only the first applies.
func TestFixSourceChecksCompatibleFixesTogether(t *testing.T) {
	src := "<?php $x = 2 *!$b-!$d;"
	res := fixWithAt(t, phpversion.PHP53, src, func(n syntax.Node) []diagnostic.TextEdit {
		sp := n.Span()
		cur := srcOf(n)
		switch cur[sp.Start:sp.End] {
		case "!$b":
			return []diagnostic.TextEdit{{Span: sp}}
		case "!$d":
			if cur[sp.Start-1] == '-' {
				return []diagnostic.TextEdit{{Span: syntax.Span{Start: sp.Start - 1, End: sp.End}, NewText: "*$d"}}
			}
		}
		return nil
	})
	if string(res.Source) != "<?php $x = 2 *-!$d;" {
		t.Fatalf("got %q", res.Source)
	}
}

// TestFixSourceRetriesFixesOnlyValidTogether: when a too-new fix forces
// the fixes to be checked one by one, two fixes that are only valid
// together are left for the next iteration instead of being lost.
func TestFixSourceRetriesFixesOnlyValidTogether(t *testing.T) {
	src := "<?php $a = !$b; $c = !$d + !$f;"
	res := fixWithAt(t, phpversion.PHP56, src, func(n syntax.Node) []diagnostic.TextEdit {
		sp := n.Span()
		text := map[string]string{"!$b": "$b ?? 1", "!$d": "($d", "!$f": "$f)"}[srcOf(n)[sp.Start:sp.End]]
		if text == "" {
			return nil
		}
		return []diagnostic.TextEdit{{Span: sp, NewText: text}}
	})
	if string(res.Source) != "<?php $a = !$b; $c = ($d + $f);" {
		t.Fatalf("got %q", res.Source)
	}
}

// TestFixSourceStopsWhenNoFixIsLeftOut: two fixes only valid together form
// newer syntax together; neither is too new alone, so the loop stops
// instead of offering them again until MaxIterations.
func TestFixSourceStopsWhenNoFixIsLeftOut(t *testing.T) {
	src := "<?php $c = !$d + !$f;"
	res := fixWithAt(t, phpversion.PHP56, src, func(n syntax.Node) []diagnostic.TextEdit {
		sp := n.Span()
		text := map[string]string{"!$d": "($d", "!$f": "$f ?? 1)"}[srcOf(n)[sp.Start:sp.End]]
		if text == "" {
			return nil
		}
		return []diagnostic.TextEdit{{Span: sp, NewText: text}}
	})
	if string(res.Source) != src || res.Iterations != 1 {
		t.Fatalf("got %q after %d iterations", res.Source, res.Iterations)
	}
}

func TestWithinVersion(t *testing.T) {
	opt := syntax.Options{Version: phpversion.PHP56}
	if !WithinVersion("x.php", []byte("<?php $a = !$b;"), syntax.ParseBest("x.php", []byte("<?php $a = (bool) $b;"), opt), opt) {
		t.Fatal("5.3 syntax rejected")
	}
	if WithinVersion("x.php", []byte("<?php $a = !$b;"), syntax.ParseBest("x.php", []byte("<?php $a = fn() => $b;"), opt), opt) {
		t.Fatal("7.4 syntax accepted at 5.6")
	}
}

func TestFixSourceSkipsCrashingFix(t *testing.T) {
	res := fixWith(t, "<?php $a = !$b;", func(syntax.Node) []diagnostic.TextEdit { panic("fix bug") })
	if res.Applied != 0 || res.Iterations != 0 {
		t.Fatalf("got %+v", res)
	}
	if _, ok := Edits(diagnostic.Fix{Edits: func() []diagnostic.TextEdit { panic("x") }}); ok {
		t.Fatal("a crashing fix reported edits")
	}
}

func TestFixSourceAppliesAFixWholeOrNotAtAll(t *testing.T) {
	// The second edit overlaps the first: none of the fix applies, where
	// Apply alone would keep the first.
	src := "<?php $a = !$b;"
	res := fixWith(t, src, func(n syntax.Node) []diagnostic.TextEdit {
		sp := n.Span()
		return []diagnostic.TextEdit{{Span: sp, NewText: "(bool) $b"}, {Span: syntax.Span{Start: sp.Start + 1, End: sp.End}, NewText: "c"}}
	})
	if string(res.Source) != src || res.Applied != 0 {
		t.Fatalf("got %+v", res)
	}
	// Edits that only touch are one fix's own business.
	res = fixWith(t, src, func(n syntax.Node) []diagnostic.TextEdit {
		sp := n.Span()
		return []diagnostic.TextEdit{{Span: syntax.Span{Start: sp.Start, End: sp.Start}, NewText: "("}, {Span: sp, NewText: "true"}, {Span: syntax.Span{Start: sp.End, End: sp.End}, NewText: ")"}}
	})
	if string(res.Source) != "<?php $a = (true);" || res.Applied != 3 {
		t.Fatalf("got %q %+v", res.Source, res)
	}
}

func TestFixSourceUndoesAnIterationAddingSyntaxErrors(t *testing.T) {
	src := "<?php $a = !$b;"
	res := fixWith(t, src, func(n syntax.Node) []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: n.Span(), NewText: "$b +"}}
	})
	if string(res.Source) != src || res.Applied != 0 || res.Iterations != 1 {
		t.Fatalf("got %q %+v", res.Source, res)
	}
}

func TestOverlapsAnyInsertions(t *testing.T) {
	ins := func(p uint32) diagnostic.TextEdit {
		return diagnostic.TextEdit{Span: syntax.Span{Start: p, End: p}, NewText: "\\"}
	}
	rep := func(s, e uint32) diagnostic.TextEdit {
		return diagnostic.TextEdit{Span: syntax.Span{Start: s, End: e}, NewText: "r"}
	}
	for _, tc := range []struct {
		a, b diagnostic.TextEdit
		want bool
	}{
		{ins(5), rep(5, 9), true},  // `\` before a call another fix rewrites
		{rep(5, 9), ins(5), true},  // same, other order
		{ins(9), rep(5, 9), true},  // insertion at the end of a replacement
		{rep(5, 9), ins(7), true},  // insertion inside
		{ins(4), rep(5, 9), false}, // disjoint
		{ins(5), ins(5), true},     // two insertions at one point
		{ins(5), ins(6), false},
		{rep(1, 3), rep(3, 5), false}, // adjacent replacements
	} {
		if got := overlapsAny([]diagnostic.TextEdit{tc.a}, []diagnostic.TextEdit{tc.b}); got != tc.want {
			t.Errorf("overlapsAny(%v, %v) = %v", tc.a.Span, tc.b.Span, got)
		}
	}
}

func TestApplySameStart(t *testing.T) {
	// Edits starting at one point are ordered by end: the insertion first.
	out, n := Apply([]byte("abcdef"), []diagnostic.TextEdit{
		{Span: syntax.Span{Start: 2, End: 4}, NewText: "XY"},
		{Span: syntax.Span{Start: 2, End: 2}, NewText: "+"},
	})
	if string(out) != "ab+XYef" || n != 2 {
		t.Fatalf("got %q (%d)", out, n)
	}
}

func TestFixSourceContextStopsWhenDone(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{fixRule{func(n syntax.Node) []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: n.Span(), NewText: "true"}}
	}}}, analysis.Config{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if res := FixSourceContext(ctx, e, "x.php", []byte("<?php $a = !$b;"), Options{}); res.Iterations != 0 || res.Applied != 0 {
		t.Fatalf("got %+v", res)
	}
}

// srcOf returns the source of the file n belongs to.
func srcOf(n syntax.Node) string {
	for n.Parent() != nil {
		n = n.Parent()
	}
	return string(n.(*syntax.File).Src)
}

func TestFixSourceLeavesHiddenFindingsAlone(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{fixRule{func(n syntax.Node) []diagnostic.TextEdit {
		sp := n.Span()
		return []diagnostic.TextEdit{{Span: syntax.Span{Start: sp.Start, End: sp.Start + 1}}}
	}}}, analysis.Config{})
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	hidden := func(src []byte, findings []diagnostic.Finding) []bool {
		calls++
		out := make([]bool, len(findings))
		for i, f := range findings {
			out[i] = string(src[f.Span.Start:f.Span.End]) == "!$a"
		}
		return out
	}
	res := FixSource(e, "x.php", []byte("<?php !$a; !$b;"), Options{Hidden: hidden})
	if string(res.Source) != "<?php !$a; $b;" || res.Applied != 1 || calls != 2 {
		t.Fatalf("got %q (%d applied, %d calls)", res.Source, res.Applied, calls)
	}
}

// A baseline entry matches its line's text: once a fix of another finding
// changes the line, the next analysis no longer hides the entry's finding,
// which must stay unfixed all the same.
func TestFixSourceKeepsFindingsHiddenAfterTheirLineChanges(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{fixRule{func(n syntax.Node) []diagnostic.TextEdit {
		sp := n.Span()
		return []diagnostic.TextEdit{{Span: syntax.Span{Start: sp.Start, End: sp.Start + 1}}}
	}}}, analysis.Config{})
	if err != nil {
		t.Fatal(err)
	}
	hidden := func(src []byte, findings []diagnostic.Finding) []bool {
		out := make([]bool, len(findings))
		for i, f := range findings {
			out[i] = string(src) == "<?php !$a; !$b;" && string(src[f.Span.Start:f.Span.End]) == "!$a"
		}
		return out
	}
	res := FixSource(e, "x.php", []byte("<?php !$a; !$b;"), Options{Hidden: hidden})
	if string(res.Source) != "<?php !$a; $b;" || res.Applied != 1 {
		t.Fatalf("got %q (%d applied)", res.Source, res.Applied)
	}
}

func TestCheckOutput(t *testing.T) {
	opt := syntax.Options{Version: phpversion.PHP74}
	cases := []struct {
		before, after string
		want          error
	}{
		{"<?php $a;", "<?php $b;", nil},
		{"<?php f(a: 1, 2);", "<?php f(a: 1, 2); $b;", nil}, // a compile error it had
		{"<?php $a;", "<?php function (", ErrUnparsable},
		{"<?php $a;", "<?php $a?->b;", ErrTooNew},
		{"<?php $a; ?>x", "<?php $a; ?>y", ErrChangesOutput},
	}
	for _, c := range cases {
		after := syntax.ParseBest("x.php", []byte(c.after), opt)
		if err := CheckOutput("x.php", []byte(c.before), after, opt); !errors.Is(err, c.want) {
			t.Errorf("%q → %q: %v, want %v", c.before, c.after, err, c.want)
		}
	}
}

func TestValidateEdits(t *testing.T) {
	sp := func(s, e uint32) diagnostic.TextEdit { return diagnostic.TextEdit{Span: syntax.Span{Start: s, End: e}} }
	for _, tc := range []struct {
		edits []diagnostic.TextEdit
		want  error
	}{
		{[]diagnostic.TextEdit{sp(3, 4), sp(0, 1)}, nil},
		{[]diagnostic.TextEdit{sp(3, 2)}, ErrInvalidEdit},
		{[]diagnostic.TextEdit{sp(0, 99)}, ErrInvalidEdit},
		{[]diagnostic.TextEdit{sp(1, 3), sp(2, 4)}, ErrConflictingEdits},
		{[]diagnostic.TextEdit{sp(1, 1), sp(1, 1)}, ErrConflictingEdits},
		{[]diagnostic.TextEdit{sp(1, 1), sp(1, 3)}, ErrConflictingEdits},
		{[]diagnostic.TextEdit{sp(1, 3), sp(3, 3)}, ErrConflictingEdits},
	} {
		if err := ValidateEdits([]byte("abcde"), tc.edits); !errors.Is(err, tc.want) {
			t.Errorf("%v: %v, want %v", tc.edits, err, tc.want)
		}
	}
}

func TestSoundAcceptsTouchingEdits(t *testing.T) {
	touching := []diagnostic.TextEdit{{Span: syntax.Span{Start: 1, End: 3}}, {Span: syntax.Span{Start: 3, End: 3}}}
	if !Sound(touching, 5) || Sound([]diagnostic.TextEdit{{Span: syntax.Span{Start: 1, End: 3}}, {Span: syntax.Span{Start: 2, End: 4}}}, 5) {
		t.Fatal("Sound")
	}
}
