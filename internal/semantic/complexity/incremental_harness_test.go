package complexity

import (
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
)

// retainedDump renders everything an Update reuses, so that an incremental
// build can be compared with a full one beyond the facts they publish.
func retainedDump(r *scanRetained) string {
	var b strings.Builder
	counts := map[string]int{}
	for _, own := range r.declared {
		for _, key := range own {
			counts[key]++
		}
	}
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fmt.Fprintf(&b, "settled %v\n", r.settled)
	for _, k := range keys {
		fmt.Fprintf(&b, "C %s %d %v %v\n", k, counts[k], r.edges[k], r.summaries[k])
		fmt.Fprintf(&b, "W %v O %v\n", r.walkOverflow[k], r.overflowed[k])
		fmt.Fprintf(&b, "S %+v\nR %+v\nA", r.sinks[k], r.returns[k])
		for _, a := range r.appends[k] {
			fmt.Fprintf(&b, " {%v %v %d %q}", a.site.Span(), a.nonempty, a.param, a.path)
		}
		b.WriteString("\n")
	}
	paths := append([]string(nil), r.order...)
	sort.Strings(paths)
	for _, p := range paths {
		fmt.Fprintf(&b, "F %s %+v %+v %v\n", p, r.scanFacts[p], r.growthFacts[p], r.declared[p])
	}
	return b.String()
}

// TestIncrementalScanEquivalence applies random edits that keep every
// declaration (statements of function bodies duplicated, deleted or
// commented out) to a PHP tree (CUSTOS_INCREMENTAL_DIR), and after each
// compares the incremental update with a full build: published facts,
// unknown reasons, digests and the whole retained state.
func TestIncrementalScanEquivalence(t *testing.T) {
	dir := os.Getenv("CUSTOS_INCREMENTAL_DIR")
	if dir == "" {
		t.Skip("set CUSTOS_INCREMENTAL_DIR")
	}
	edits, _ := strconv.Atoi(os.Getenv("CUSTOS_INCREMENTAL_EDITS"))
	if edits == 0 {
		edits = 200
	}
	seed, _ := strconv.ParseInt(os.Getenv("CUSTOS_INCREMENTAL_SEED"), 10, 64)
	var files []*syntax.File
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".php") && len(files) < 4096 {
			if src, err := os.ReadFile(path); err == nil && len(src) < 1<<20 {
				if f := syntax.ParseBest(path, src, syntax.Options{}); len(f.Errors) == 0 {
					files = append(files, f)
				}
			}
		}
		return nil
	})
	runEquivalence(t, files, edits, seed)
}

func runEquivalence(t *testing.T, files []*syntax.File, edits int, seed int64) {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	ix := index.New(nil)
	for _, f := range files {
		ix.Add(index.Extract(f))
	}
	php := phpversion.PHP84
	snapshot := BuildRetainedScanSnapshot(files, ix, php, syntax.Options{})
	var fullTime, incTime time.Duration
	applied, skipped := 0, 0
	for applied < edits && skipped < 100*edits {
		i := rng.Intn(len(files))
		next, ok := mutateBody(rng, files[i], files[rng.Intn(len(files))])
		if !ok {
			skipped++
			continue
		}
		applied++
		// The index follows the edit, as an editor's does: a summary kept from
		// an answer the edit changed would differ from a full build's.
		ix.Add(index.Extract(next))
		current := append([]*syntax.File(nil), files...)
		current[i] = next
		// An editor reorders files as documents open: half the edits also
		// move files around.
		if rng.Intn(2) == 0 {
			rng.Shuffle(len(current), func(a, b int) { current[a], current[b] = current[b], current[a] })
		}
		start := time.Now()
		updated := snapshot.Update(current, ix, php, syntax.Options{})
		incTime += time.Since(start)
		start = time.Now()
		full := BuildRetainedScanSnapshot(current, ix, php, syntax.Options{})
		fullTime += time.Since(start)
		for _, f := range current {
			a := fmt.Sprintf("%+v %q", full.Facts(f), full.Unknown(f))
			b := fmt.Sprintf("%+v %q", updated.Facts(f), updated.Unknown(f))
			if a != b {
				t.Fatalf("edit %d in %s: %s differs\nfull:        %s\nincremental: %s", applied, next.Path, f.Path, a, b)
			}
		}
		if full.DiagnosticDigest() != updated.DiagnosticDigest() {
			t.Fatalf("edit %d in %s: digest differs", applied, next.Path)
		}
		if a, b := retainedDump(full.retained), retainedDump(updated.retained); a != b && os.Getenv("CUSTOS_INCREMENTAL_FACTS_ONLY") == "" {
			al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
			for j := range min(len(al), len(bl)) {
				if al[j] != bl[j] {
					context := ""
					for k := j; k >= 0; k-- {
						if strings.HasPrefix(al[k], "C ") {
							context = al[k]
							break
						}
					}
					t.Fatalf("edit %d in %s: retained state differs at %s\nfull:        %s\nincremental: %s", applied, next.Path, context, al[j], bl[j])
				}
			}
			t.Fatalf("edit %d in %s: retained state differs in length", applied, next.Path)
		}
		files, snapshot = current, updated
	}
	if applied > 0 {
		t.Logf("%d files, %d edits (%d skipped): full %v/edit, incremental %v/edit", len(files), applied, skipped, fullTime/time.Duration(applied), incTime/time.Duration(applied))
	}
}

// mutateBody edits one statement of a random function or method body of f,
// keeping its declarations; false when f has none or the edit changes them.
func mutateBody(rng *rand.Rand, f, donor *syntax.File) (*syntax.File, bool) {
	bodiesOf := func(f *syntax.File) []*syntax.Block {
		var bodies []*syntax.Block
		syntax.Inspect(f, func(n syntax.Node) bool {
			switch n.(type) {
			case *syntax.Function, *syntax.Method:
				if b := syntax.FuncLikeBody(n); b != nil && len(b.Stmts) > 0 {
					bodies = append(bodies, b)
				}
			}
			return true
		})
		return bodies
	}
	bodies := bodiesOf(f)
	if len(bodies) == 0 {
		return nil, false
	}
	body := bodies[rng.Intn(len(bodies))]
	sp := body.Stmts[rng.Intn(len(body.Stmts))].Span()
	src := f.Src
	var out []byte
	switch rng.Intn(4) {
	case 0: // copy a statement of the same file before this one
		other := bodies[rng.Intn(len(bodies))]
		dup := other.Stmts[rng.Intn(len(other.Stmts))].Span()
		out = append(append(append(append([]byte(nil), src[:sp.Start]...), src[dup.Start:dup.End]...), '\n'), src[sp.Start:]...)
	case 3: // copy a statement of another file, which may call its helpers
		donated := bodiesOf(donor)
		if len(donated) == 0 {
			return nil, false
		}
		other := donated[rng.Intn(len(donated))]
		dup := other.Stmts[rng.Intn(len(other.Stmts))].Span()
		out = append(append(append(append([]byte(nil), src[:sp.Start]...), donor.Src[dup.Start:dup.End]...), '\n'), src[sp.Start:]...)
	case 1: // delete it
		out = append(append([]byte(nil), src[:sp.Start]...), src[sp.End:]...)
	default: // comment it out
		out = append(append(append(append([]byte(nil), src[:sp.Start]...), "/* "...), src[sp.Start:sp.End]...), " */"...)
		out = append(out, src[sp.End:]...)
	}
	next := syntax.ParseBest(f.Path, out, syntax.Options{})
	if len(next.Errors) > 0 || scanDeclarations(index.Extract(f)) != scanDeclarations(index.Extract(next)) {
		return nil, false
	}
	return next, true
}
