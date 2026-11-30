package complexity

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/semantic/index"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

var fixtureMarkup = regexp.MustCompile(`</?(warning|error|weak_warning|info)( descr="[^"]*")?>`)

// complexityFixtures parses the own fixtures of the scan and growth rules,
// markup removed: small programs full of the patterns the snapshot models.
func complexityFixtures(t *testing.T) []*syntax.File {
	t.Helper()
	var files []*syntax.File
	for _, prefix := range []string{"growing", "repeated", "loopinvariant", "unbounded", "regex", "generated"} {
		paths, err := filepath.Glob(filepath.Join("..", "..", "inspection", "rules", prefix+"*", "testdata", "*.php"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			if strings.HasSuffix(path, ".fixed.php") {
				continue
			}
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if f := syntax.ParseBest(path, fixtureMarkup.ReplaceAll(src, nil), syntax.Options{}); len(f.Errors) == 0 {
				files = append(files, f)
			}
		}
	}
	if len(files) < 100 {
		t.Fatalf("only %d fixtures", len(files))
	}
	return files
}

// An incremental update after random body edits ends exactly where a full
// build does: published facts, unknown reasons, digests and retained state.
func TestIncrementalMatchesFullBuild(t *testing.T) {
	edits := 150
	if testing.Short() {
		edits = 30
	}
	runEquivalence(t, complexityFixtures(t), edits, 1)
}

func TestUpdateFallsBackToFullBuild(t *testing.T) {
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	callerSrc := `<?php function a($s){for($p=0;$p<10;$p++){b(substr($s,0,$p));}}`
	helperSrc := `<?php function b($s){return grapheme_strlen($s);}`
	a, b := parse("a.php", callerSrc), parse("b.php", helperSrc)
	php := phpversion.PHP84
	retained := BuildRetainedScanSnapshot([]*syntax.File{a, b}, nil, php, syntax.Options{})
	if retained.retained == nil || BuildScanSnapshot([]*syntax.File{a, b}, nil, php).retained != nil {
		t.Fatal("retention")
	}
	if same := retained.WithIncompleteScope().Update([]*syntax.File{parse("a.php", callerSrc), parse("b.php", helperSrc)}, nil, php, syntax.Options{}); same.retained != retained.retained || same.IncompleteScope() {
		t.Fatal("an unchanged project rebuilt, or kept the earlier scope's completeness")
	}
	incremental := func(s *ScanSnapshot) bool { return s.retained.incremental }
	edited := parse("a.php", `<?php function a($s){for($p=0;$p<10;$p++){echo 1;b(substr($s,0,$p));}}`)
	if got := retained.Update([]*syntax.File{edited, parse("b.php", helperSrc)}, nil, php, syntax.Options{}); !incremental(got) || len(got.Facts(edited)) != 1 {
		t.Fatal("an edited body did not update incrementally")
	}
	// Files are matched by path: an editor reorders them as documents open.
	reordered := []*syntax.File{parse("b.php", helperSrc), edited}
	if got := retained.Update(reordered, nil, php, syntax.Options{}); !incremental(got) || retainedDump(got.retained) != retainedDump(BuildRetainedScanSnapshot(reordered, nil, php, syntax.Options{}).retained) {
		t.Fatal("reordered files did not update incrementally to a full build's state")
	}
	fresh := func() []*syntax.File {
		return []*syntax.File{parse("a.php", `<?php function a($s){echo 2;}`), parse("b.php", helperSrc)}
	}
	for name, got := range map[string]*ScanSnapshot{
		"no retained state": BuildScanSnapshot([]*syntax.File{a, b}, nil, php).Update(fresh(), nil, php, syntax.Options{}),
		"nil snapshot":      (*ScanSnapshot)(nil).Update(fresh(), nil, php, syntax.Options{}),
		"other version":     retained.Update(fresh(), nil, phpversion.PHP80, syntax.Options{}),
		"other file count":  retained.Update(fresh()[:1], nil, php, syntax.Options{}),
		"duplicate path":    retained.Update([]*syntax.File{fresh()[0], fresh()[0]}, nil, php, syntax.Options{}),
		"unknown file":      retained.Update([]*syntax.File{fresh()[0], parse("c.php", helperSrc)}, nil, php, syntax.Options{}),
		"new declaration":   retained.Update([]*syntax.File{parse("a.php", `<?php function a($s){} function z(){}`), parse("b.php", helperSrc)}, nil, php, syntax.Options{}),
	} {
		if got.retained == nil || incremental(got) {
			t.Fatal(name, "was not rebuilt in full")
		}
	}
	// A body past the declaration budget hides the declarations after it:
	// the update matches a full build of the files.
	small := parse("a.php", `<?php function a($s){} function late(){}`)
	base := BuildRetainedScanSnapshot([]*syntax.File{small, b}, nil, php, syntax.Options{})
	large := []*syntax.File{parse("a.php", `<?php function a($s){`+strings.Repeat("echo 1;", 9000)+`} function late(){}`), parse("b.php", helperSrc)}
	if got, full := base.Update(large, nil, php, syntax.Options{}), BuildRetainedScanSnapshot(large, nil, php, syntax.Options{}); incremental(got) || retainedDump(got.retained) != retainedDump(full.retained) || slices.Contains(got.retained.declared["a.php"], "late") {
		t.Fatal("hidden declarations updated incrementally")
	}
}

// Callables an edit cannot reach keep their facts, by-reference appends and
// budget overflows; those it reaches are walked again. Either way the
// update matches a full build.
func TestIncrementalKeepsUnreachedState(t *testing.T) {
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	huge := "<?php function huge($s){" + strings.Repeat("$x = 1;", 3000) + "}"
	sources := map[string]string{
		"huge.php":   huge,
		"suffix.php": `<?php function suffix($s,$p){$x=substr($s,$p);echo $x;}`,
		"push.php":   `<?php function push(array &$items, $v){ $items[] = $v; }`,
		"shape.php":  `<?php abstract class Shape { abstract function area(); static function make(){ return static::build(); } static function build(){ return new Circle(); } function twice(){ return $this->area() + self::make(); } } final class Circle extends Shape { function __construct(){} function area(){ return 1; } }`,
		"edit.php":   `<?php function edit($s){ return strlen($s); }`,
	}
	order := []string{"edit.php", "huge.php", "push.php", "shape.php", "suffix.php"}
	files := func(over map[string]string) []*syntax.File {
		var out []*syntax.File
		for _, path := range order {
			src := sources[path]
			if o, ok := over[path]; ok {
				src = o
			}
			out = append(out, parse(path, src))
		}
		return out
	}
	php := phpversion.PHP84
	base := BuildRetainedScanSnapshot(files(nil), nil, php, syntax.Options{})
	if !base.retained.walkOverflow["huge"] || !base.retained.overflowed["huge"] || len(base.retained.appends["push"]) == 0 || len(base.retained.scanFacts["suffix.php"]) == 0 {
		t.Fatal("fixture does not exercise retained state", base.retained.walkOverflow, base.retained.overflowed)
	}
	for _, over := range []map[string]string{
		{"edit.php": `<?php function edit($s){ echo 1; return strlen($s); }`},
		{"huge.php": strings.Replace(huge, "$x = 1;", "$x = 2;", 1)},
		{"shape.php": strings.Replace(sources["shape.php"], "return 1;", "return 2;", 1)},
	} {
		next := files(over)
		got, full := base.Update(next, nil, php, syntax.Options{}), BuildRetainedScanSnapshot(next, nil, php, syntax.Options{})
		if retainedDump(got.retained) != retainedDump(full.retained) {
			t.Fatal("update differs from a full build", over)
		}
		for _, f := range next {
			if a, b := fmt.Sprintf("%+v %q", got.Facts(f), got.Unknown(f)), fmt.Sprintf("%+v %q", full.Facts(f), full.Unknown(f)); a != b {
				t.Fatal(f.Path, a, b)
			}
		}
	}
}

// Merging summaries keeps them in one order whatever order the facts
// arrive in.
func TestSummariesMergeCanonically(t *testing.T) {
	parse := func(src string) *syntax.File { return syntax.ParseBest("m.php", []byte(src), syntax.Options{}) }
	m := &scanModel{summaries: map[string][]helperScan{}}
	c := &scanCallable{key: "f"}
	for _, h := range []helperScan{{source: 2}, {source: 1, unicode: true}, {source: 1}, {source: 1, offset: 3}, {source: 1, next: 2}, {source: 1, property: "p"}} {
		m.remember(c, h)
	}
	if fmt.Sprint(m.summaries["f"]) != fmt.Sprint([]helperScan{{source: 1}, {source: 1, unicode: true}, {source: 1, property: "p"}, {source: 1, next: 2}, {source: 1, offset: 3}, {source: 2}}) {
		t.Fatal(m.summaries["f"])
	}
	g := &growthModel{sinks: map[string][]growthSink{}}
	g.remember(c, growthPart{param: 0, path: "", excluded: map[string]bool{}}, "zeta")
	g.remember(c, growthPart{param: 0, path: "", excluded: map[string]bool{}}, "alpha")
	g.remember(c, growthPart{param: 0, path: "", excluded: map[string]bool{}}, "omega")
	g.remember(c, growthPart{param: 0, path: "", stringOnly: true, excluded: map[string]bool{}}, "beta")
	if len(g.sinks["f"]) != 2 || g.sinks["f"][0].via != "alpha" || !g.sinks["f"][1].stringOnly {
		t.Fatal(g.sinks["f"])
	}
	f := parse(`<?php $a = 1; $b = 2;`)
	first, second := f.Stmts[0].(*syntax.ExprStmt).Expr.(*syntax.Assign), f.Stmts[1].(*syntax.ExprStmt).Expr.(*syntax.Assign)
	appends := []growthAppend{{site: second}, {site: first, param: 1}, {site: first}, {site: first, path: "x"}, {site: first, nonempty: true}}
	slices.SortFunc(appends, compareAppend)
	if appends[0] != (growthAppend{site: first}) || appends[1].nonempty != true || appends[2].path != "x" || appends[3].param != 1 || appends[4].site != second {
		t.Fatal(appends)
	}
	sinks := []growthSink{{via: "b"}, {sets: []int{1}}, {needles: []int{1}}, {separators: []int{1}}, {setSkipEmpty: true}, {nonempty: true}, {excluded: []string{"x"}}, {location: "l"}, {stringOnly: true}, {conditional: true}, {path: "p"}, {param: 1}, {kind: GrowingCollectionSearch}, {}}
	slices.SortFunc(sinks, compareSink)
	want := []growthSink{{}, {via: "b"}, {sets: []int{1}}, {needles: []int{1}}, {separators: []int{1}}, {setSkipEmpty: true}, {nonempty: true}, {excluded: []string{"x"}}, {location: "l"}, {stringOnly: true}, {conditional: true}, {path: "p"}, {param: 1}, {kind: GrowingCollectionSearch}}
	if fmt.Sprint(sinks) != fmt.Sprint(want) {
		t.Fatal(sinks)
	}
}

// Two consumers of the same parameter merge into one sink.
func TestRepeatedConsumersMerge(t *testing.T) {
	f := syntax.ParseBest("c.php", []byte(`<?php function search($a,$n){in_array($n,$a,true);in_array($n,$a,true);implode(',',$a);implode(';',$a);}function f($items){$a=[];foreach($items as$v){$a[]=1;search($a,'x');}}`), syntax.Options{})
	snapshot := BuildRetainedScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84, syntax.Options{})
	kinds := map[ScanKind]int{}
	for _, sink := range snapshot.retained.sinks[`search`] {
		kinds[sink.kind]++
	}
	for kind, n := range kinds {
		if n != 1 {
			t.Fatal(kind, n, snapshot.retained.sinks)
		}
	}
	if len(kinds) == 0 {
		t.Fatal("no consumer sinks", snapshot.retained.sinks)
	}
}

func TestMinFactIsOrderIndependent(t *testing.T) {
	a, b := ScanFact{Kind: GrowingStateSerialization, Via: "alpha"}, ScanFact{Kind: GrowingStateSerialization, Via: "beta", Conditional: true}
	if minFact(a, b).Via != "alpha" || minFact(b, a).Via != "alpha" {
		t.Fatal("merge depends on arrival order")
	}
}

// matchesFull fails unless updating base with files ends where a full build
// of them does, and reports whether the update was incremental.
func matchesFull(t *testing.T, base *ScanSnapshot, files []*syntax.File, opt syntax.Options) bool {
	t.Helper()
	got, full := base.Update(files, nil, phpversion.PHP84, opt), BuildRetainedScanSnapshot(files, nil, phpversion.PHP84, opt)
	if a, b := retainedDump(got.retained), retainedDump(full.retained); a != b {
		t.Fatalf("update differs from a full build:\n%s\n---\n%s", a, b)
	}
	return got.retained.incremental
}

func TestIncrementalReviewCases(t *testing.T) {
	parse := func(path, src string, opt syntax.Options) *syntax.File {
		return syntax.ParseBest(path, []byte(src), opt)
	}
	plain := syntax.Options{}
	php := phpversion.PHP84

	// Editing an inherited constructor walks the callers constructing the
	// subclass again.
	base := `<?php class Base { public $p; function __construct($s){ $this->p = $s; } } class Child extends Base { function scan(){ return grapheme_strlen($this->p); } }`
	caller := parse("caller.php", `<?php function run($text){ for($i=0;$i<10;$i++){ (new Child(substr($text,0,$i)))->scan(); } }`, plain)
	files := []*syntax.File{parse("base.php", base, plain), caller}
	snapshot := BuildRetainedScanSnapshot(files, nil, php, plain)
	if !slices.Contains(snapshot.retained.edges["run"], "base::__construct") {
		t.Fatal("inherited constructor edge", snapshot.retained.edges["run"])
	}
	if !matchesFull(t, snapshot, []*syntax.File{parse("base.php", strings.Replace(base, "$this->p = $s;", "/* edited */ $this->p = $s;", 1), plain), caller}, plain) {
		t.Fatal("a constructor body edit rebuilt in full")
	}

	// A chain longer than the passes allow never settles: an update builds
	// in full, as does one after it.
	var chain strings.Builder
	chain.WriteString(`<?php function f00($s){for($p=0;$p<10;$p++){f01(substr($s,0,$p));}}`)
	for i := 1; i < scanMaxPasses+4; i++ {
		fmt.Fprintf(&chain, "function f%02d($s){return f%02d($s);}", i, i+1)
	}
	fmt.Fprintf(&chain, "function f%02d($s){return grapheme_strlen($s);}", scanMaxPasses+4)
	long := []*syntax.File{parse("chain.php", chain.String(), plain), parse("edit.php", `<?php function edit(){}`, plain)}
	unsettled := BuildRetainedScanSnapshot(long, nil, php, plain)
	if unsettled.retained.settled || matchesFull(t, unsettled, []*syntax.File{long[0], parse("edit.php", `<?php function edit(){ /* edited */ }`, plain)}, plain) {
		t.Fatal("an unsettled build was updated incrementally")
	}
	var brief strings.Builder
	brief.WriteString(`<?php function f00($s){for($p=0;$p<10;$p++){f01(substr($s,0,$p));}}`)
	for i := 1; i < 8; i++ {
		fmt.Fprintf(&brief, "function f%02d($s){return f%02d($s);}", i, i+1)
	}
	brief.WriteString("function f08($s){return grapheme_strlen($s);}")
	short := []*syntax.File{parse("chain.php", brief.String(), plain), long[1]}
	settled := BuildRetainedScanSnapshot(short, nil, php, plain)
	if !settled.retained.settled || !matchesFull(t, settled, []*syntax.File{short[0], parse("edit.php", `<?php function edit(){ /* edited */ }`, plain)}, plain) {
		t.Fatal("a settled build was not updated incrementally")
	}
	// A body edit lengthening a chain past the passes builds in full.
	broken := strings.Replace(chain.String(), "function f30($s){return f31($s);}", "function f30($s){return f31(/* $s */);}", 1)
	cut := BuildRetainedScanSnapshot([]*syntax.File{parse("chain.php", broken, plain), long[1]}, nil, php, plain)
	if !cut.retained.settled || matchesFull(t, cut, []*syntax.File{parse("chain.php", chain.String(), plain), long[1]}, plain) {
		t.Fatal("an edit lengthening a chain past the passes updated incrementally", cut.retained.settled)
	}

	// A file that starts declaring a callable, the code before it no longer
	// exceeding the declaration budget, builds in full.
	padded := `<?php ` + strings.Repeat("$x = 1;", 6000) + ` function helper($s){ return grapheme_strlen($s); }`
	user := parse("user.php", `<?php function run($text){ for($i=0;$i<10;$i++){ helper(substr($text,0,$i)); } }`, plain)
	hidden := BuildRetainedScanSnapshot([]*syntax.File{parse("helper.php", padded, plain), user}, nil, php, plain)
	if matchesFull(t, hidden, []*syntax.File{parse("helper.php", strings.Replace(padded, strings.Repeat("$x = 1;", 6000), "", 1), plain), user}, plain) {
		t.Fatal("a file that started declaring updated incrementally")
	}

	// Declarations are compared under the options the files were parsed with.
	shortTags := syntax.Options{ShortOpenTag: true}
	tagged := []*syntax.File{parse("a.php", `<? class A { public $p; function f(){ return 1; } }`, shortTags)}
	opened := BuildRetainedScanSnapshot(tagged, nil, php, shortTags)
	if matchesFull(t, opened, []*syntax.File{parse("a.php", `<? class A { public $p; function f(){ return 1; } function __get($n){} }`, shortTags)}, shortTags) {
		t.Fatal("a declaration change behind a short open tag updated incrementally")
	}
	if !matchesFull(t, opened, []*syntax.File{parse("a.php", `<? class A { public $p; function f(){ return 2; } }`, shortTags)}, shortTags) {
		t.Fatal("a body edit behind a short open tag rebuilt in full")
	}
}

func BenchmarkScanSnapshotUpdate(b *testing.B) {
	t := &testing.T{}
	files := complexityFixtures(t)
	php := phpversion.PHP84
	base := BuildRetainedScanSnapshot(files, nil, php, syntax.Options{})
	edited := append([]*syntax.File(nil), files...)
	rng := rand.New(rand.NewSource(1))
	for i := 0; ; i++ {
		if next, ok := mutateBody(rng, files[i%len(files)], files[0]); ok {
			edited[i%len(files)] = next
			break
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		base.Update(edited, nil, php, syntax.Options{})
	}
}

// An edit changing only what extraction derives from a body, such as
// whether a method returns a value, still updates incrementally, against an
// index that follows the edit.
func TestBodyFactEditUpdatesIncrementally(t *testing.T) {
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	helper := `<?php class H { function decode($s){ return grapheme_strlen($s); } function idle(){} }`
	caller := parse("caller.php", `<?php function run($text){ $h = new H(); for($i=0;$i<10;$i++){ $h->decode(substr($text,0,$i)); } }`)
	files := []*syntax.File{parse("h.php", helper), caller}
	ix := index.New(nil)
	for _, f := range files {
		ix.Add(index.Extract(f))
	}
	php := phpversion.PHP84
	base := BuildRetainedScanSnapshot(files, ix, php, syntax.Options{})
	edited := parse("h.php", strings.Replace(helper, "function idle(){}", "function idle(){ return 1; }", 1))
	if index.SameDeclarations(index.Extract(files[0]), index.Extract(edited)) {
		t.Fatal("the edit changes no body fact")
	}
	ix.Add(index.Extract(edited))
	next := []*syntax.File{edited, caller}
	got, full := base.Update(next, ix, php, syntax.Options{}), BuildRetainedScanSnapshot(next, ix, php, syntax.Options{})
	if !got.retained.incremental || retainedDump(got.retained) != retainedDump(full.retained) {
		t.Fatal("a body-fact edit did not update incrementally to a full build's state")
	}
}

// The comparison leaves out exactly the body facts, without changing the
// symbols it reads.
func TestScanDeclarationsIgnoreBodyFacts(t *testing.T) {
	symbols := func(m index.Method, f index.Function) *index.FileSymbols {
		return &index.FileSymbols{Classes: []*index.Class{{FQN: "A", Methods: map[string]*index.Method{"m": &m}}}, Functions: []*index.Function{&f}}
	}
	plain := symbols(index.Method{Name: "m"}, index.Function{FQN: "f"})
	body := symbols(index.Method{Name: "m", ReturnsValue: true, EmptyBody: true, StoresParams: true, ForwardsMessage: true, ReadsArgs: true, CSPRNG: true, Inits: []string{"p"}, Stores: []string{"q"}, ParentCalls: []string{"r"}}, index.Function{FQN: "f", ReadsArgs: true, CSPRNG: true})
	if scanDeclarations(plain) != scanDeclarations(body) || !body.Classes[0].Methods["m"].EmptyBody || !body.Functions[0].CSPRNG {
		t.Fatal("body facts compared, or cleared in the symbols")
	}
	if scanDeclarations(plain) == scanDeclarations(symbols(index.Method{Name: "m", Static: true}, index.Function{FQN: "f"})) {
		t.Fatal("a declaration change ignored")
	}
}

func TestSnapshotHasAndSame(t *testing.T) {
	f := syntax.ParseBest("a.php", []byte(`<?php echo 1;`), syntax.Options{})
	s := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	other := syntax.ParseBest("a.php", []byte(`<?php echo 2;`), syntax.Options{})
	var none *ScanSnapshot
	if !s.Has("a.php") || s.Has("b.php") || none.Has("a.php") {
		t.Fatal("Has")
	}
	if !s.Same(f) || s.Same(other) || s.Same(syntax.ParseBest("b.php", f.Src, syntax.Options{})) || none.Same(f) {
		t.Fatal("Same")
	}
}
