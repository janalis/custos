package complexity

import (
	"bytes"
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
	runEquivalence(t, files, edits, seed, os.Getenv("CUSTOS_INCREMENTAL_DECLS") != "")
}

// runEquivalence applies edits to files, half of them changing declarations
// with decls.
func runEquivalence(t *testing.T, files []*syntax.File, edits int, seed int64, decls bool) {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	// Files are indexed with their digests, as an editor does: an edit
	// keeping the declarations of names the index holds alone asks nothing
	// again.
	ix := index.New(nil)
	add := func(f *syntax.File) {
		fs := index.Extract(f)
		fs.Digest = index.Digest(f)
		ix.Add(fs)
	}
	for _, f := range files {
		add(f)
	}
	php := phpversion.PHP84
	snapshot := BuildRetainedScanSnapshot(files, ix, php, syntax.Options{})
	var fullTime, incTime time.Duration
	applied, skipped := 0, 0
	for applied < edits && skipped < 100*edits {
		i := rng.Intn(len(files))
		mutate := mutateBody
		if decls && rng.Intn(2) == 0 {
			mutate = mutateDecl
		}
		next, ok := mutate(rng, files[i], files[rng.Intn(len(files))])
		if !ok {
			skipped++
			continue
		}
		applied++
		// The index follows the edit, as an editor's does: a summary kept from
		// an answer the edit changed would differ from a full build's.
		add(next)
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

// mutateBody edits one statement of a random function or method body of f;
// false when f has none or the result does not parse.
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
	if len(next.Errors) > 0 {
		return nil, false
	}
	return next, true
}

// mutateDecl edits the declarations of f: a function or method renamed,
// deleted, duplicated or given other modifiers or parameters, a class member
// deleted or added, a parent class changed, a constant, function or class
// (copied from donor) added. False when the result does not parse.
func mutateDecl(rng *rand.Rand, f, donor *syntax.File) (*syntax.File, bool) {
	var funcs, methods []syntax.Node
	var classes []*syntax.ClassLike
	collect := func(file *syntax.File, funcs, methods *[]syntax.Node, classes *[]*syntax.ClassLike) {
		syntax.Inspect(file, func(n syntax.Node) bool {
			switch x := n.(type) {
			case *syntax.Function:
				*funcs = append(*funcs, x)
			case *syntax.Method:
				*methods = append(*methods, x)
			case *syntax.ClassLike:
				if x.Name != nil {
					*classes = append(*classes, x)
				}
			}
			return true
		})
	}
	collect(f, &funcs, &methods, &classes)
	var donorFuncs, donorMethods []syntax.Node
	var donorClasses []*syntax.ClassLike
	collect(donor, &donorFuncs, &donorMethods, &donorClasses)
	src := f.Src
	splice := func(start, end uint32, insert string) []byte {
		return append(append(append([]byte(nil), src[:start]...), insert...), src[end:]...)
	}
	pick := func(nodes []syntax.Node) syntax.Node {
		if len(nodes) == 0 {
			return nil
		}
		return nodes[rng.Intn(len(nodes))]
	}
	nameOf := func(n syntax.Node) *syntax.Identifier {
		if m, ok := n.(*syntax.Method); ok {
			return m.Name
		}
		return n.(*syntax.Function).Name
	}
	// header is the span from a callable's start to its parameters.
	header := func(n syntax.Node) (uint32, uint32) {
		return n.Span().Start, nameOf(n).Span().Start
	}
	var out []byte
	switch rng.Intn(13) {
	case 0: // rename a function or method
		n := pick(append(append([]syntax.Node(nil), funcs...), methods...))
		if n == nil {
			return nil, false
		}
		name := nameOf(n)
		out = splice(name.Span().Start, name.Span().End, name.Value+"Mut")
	case 1: // delete a class member
		if len(classes) == 0 {
			return nil, false
		}
		c := classes[rng.Intn(len(classes))]
		if len(c.Members) == 0 {
			return nil, false
		}
		sp := c.Members[rng.Intn(len(c.Members))].Span()
		out = splice(sp.Start, sp.End, "")
	case 2: // duplicate a method under another name
		n := pick(methods)
		if n == nil {
			return nil, false
		}
		sp, name := n.Span(), nameOf(n).Span()
		text := string(src[sp.Start:name.Start]) + nameOf(n).Value + "Copy" + string(src[name.End:sp.End])
		out = splice(sp.End, sp.End, "\n"+text)
	case 3: // duplicate a function, here or from donor
		if n := pick(funcs); n != nil && rng.Intn(2) == 0 {
			sp := n.Span()
			out = splice(sp.End, sp.End, "\n"+string(src[sp.Start:sp.End]))
		} else if n := pick(donorFuncs); n != nil {
			sp := n.Span()
			out = splice(uint32(len(src)), uint32(len(src)), "\n"+string(donor.Src[sp.Start:sp.End]))
		} else {
			return nil, false
		}
	case 4, 5: // toggle static or final
		n := pick(methods)
		if n == nil {
			return nil, false
		}
		modifier := "static "
		if rng.Intn(2) == 0 {
			modifier = "final "
		}
		start, end := header(n)
		head := string(src[start:end])
		if i := strings.Index(head, modifier); i >= 0 {
			out = splice(start+uint32(i), start+uint32(i+len(modifier)), "")
		} else if i := strings.LastIndex(head, "function"); i >= 0 {
			out = splice(start+uint32(i), start+uint32(i), modifier)
		} else {
			return nil, false
		}
	case 6: // change a method's visibility
		n := pick(methods)
		if n == nil {
			return nil, false
		}
		start, end := header(n)
		head := string(src[start:end])
		for _, swap := range [][2]string{{"private ", "public "}, {"public ", "private "}, {"protected ", "private "}} {
			if i := strings.Index(head, swap[0]); i >= 0 {
				out = splice(start+uint32(i), start+uint32(i+len(swap[0])), swap[1])
				break
			}
		}
		if out == nil {
			out = splice(start, start, "private ")
		}
	case 7: // add a parameter
		n := pick(append(append([]syntax.Node(nil), funcs...), methods...))
		if n == nil {
			return nil, false
		}
		name := nameOf(n).Span()
		i := bytes.IndexByte(src[name.End:], '(')
		if i < 0 {
			return nil, false
		}
		at := name.End + uint32(i) + 1
		param := "$mutArg = null"
		if !bytes.HasPrefix(bytes.TrimLeft(src[at:], " \t\r\n"), []byte(")")) {
			param += ", "
		}
		out = splice(at, at, param)
	case 8: // remove or set a parent class
		if len(classes) == 0 {
			return nil, false
		}
		c := classes[rng.Intn(len(classes))]
		if c.ClassKind != syntax.KindClass {
			return nil, false
		}
		if len(c.Extends) > 0 {
			head := string(src[c.Name.Span().End:c.Extends[0].Span().Start])
			i := strings.LastIndex(head, "extends")
			if i < 0 {
				return nil, false
			}
			out = splice(c.Name.Span().End+uint32(i), c.Extends[0].Span().End, "")
		} else {
			parents := index.Extract(donor).Classes
			if len(parents) == 0 {
				return nil, false
			}
			out = splice(c.Name.Span().End, c.Name.Span().End, " extends \\"+parents[rng.Intn(len(parents))].FQN)
		}
	case 9, 10: // add a magic getter or a property
		if len(classes) == 0 {
			return nil, false
		}
		c := classes[rng.Intn(len(classes))]
		member := "public $mutP;"
		if rng.Intn(2) == 0 {
			member = "public function __get($n) { return null; }"
		}
		out = splice(c.LBrace.End, c.LBrace.End, member)
	case 11: // add a constant or a function
		tail := "\nconst SORT_STRING = 1;\n"
		if rng.Intn(2) == 0 {
			tail = "\nfunction mutF($s) { return strlen($s); }\n"
		}
		out = splice(uint32(len(src)), uint32(len(src)), tail)
	default: // copy a class of donor under another name
		if len(donorClasses) == 0 {
			return nil, false
		}
		c := donorClasses[rng.Intn(len(donorClasses))]
		sp, name := c.Span(), c.Name.Span()
		text := string(donor.Src[sp.Start:name.Start]) + c.Name.Value + "Mut" + string(donor.Src[name.End:sp.End])
		out = splice(uint32(len(src)), uint32(len(src)), "\n"+text)
	}
	next := syntax.ParseBest(f.Path, out, syntax.Options{})
	if len(next.Errors) > 0 {
		return nil, false
	}
	return next, true
}
