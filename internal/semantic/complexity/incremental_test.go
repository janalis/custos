package complexity

import (
	"bytes"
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

// An incremental update after random edits, to bodies and to declarations,
// ends exactly where a full build does: published facts, unknown reasons,
// digests and retained state.
func TestIncrementalMatchesFullBuild(t *testing.T) {
	edits := 150
	if testing.Short() {
		edits = 30
	}
	runEquivalence(t, complexityFixtures(t), edits, 1, true)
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
	} {
		if got.retained == nil || incremental(got) {
			t.Fatal(name, "was not rebuilt in full")
		}
	}
	// A new declaration updates incrementally, as does a body past the
	// declaration budget hiding the declarations after it: the update matches
	// a full build of the files.
	declaring := []*syntax.File{parse("a.php", `<?php function a($s){} function z(){}`), parse("b.php", helperSrc)}
	if !matchesFull(t, retained, declaring, syntax.Options{}) {
		t.Fatal("a new declaration rebuilt in full")
	}
	small := parse("a.php", `<?php function a($s){} function late(){}`)
	base := BuildRetainedScanSnapshot([]*syntax.File{small, b}, nil, php, syntax.Options{})
	large := []*syntax.File{parse("a.php", `<?php function a($s){`+strings.Repeat("echo 1;", 9000)+`} function late(){}`), parse("b.php", helperSrc)}
	if got := base.Update(large, nil, php, syntax.Options{}); !matchesFull(t, base, large, syntax.Options{}) || slices.Contains(got.retained.declared["a.php"], "late") {
		t.Fatal("hidden declarations did not update incrementally to a full build's state")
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
	// exceeding the declaration budget, updates its callers.
	padded := `<?php ` + strings.Repeat("$x = 1;", 6000) + ` function helper($s){ return grapheme_strlen($s); }`
	user := parse("user.php", `<?php function run($text){ for($i=0;$i<10;$i++){ helper(substr($text,0,$i)); } }`, plain)
	hidden := BuildRetainedScanSnapshot([]*syntax.File{parse("helper.php", padded, plain), user}, nil, php, plain)
	if !matchesFull(t, hidden, []*syntax.File{parse("helper.php", strings.Replace(padded, strings.Repeat("$x = 1;", 6000), "", 1), plain), user}, plain) {
		t.Fatal("a file that started declaring rebuilt in full")
	}

	// Files parsed with other options update alike.
	shortTags := syntax.Options{ShortOpenTag: true}
	tagged := []*syntax.File{parse("a.php", `<? class A { public $p; function f(){ return 1; } }`, shortTags)}
	opened := BuildRetainedScanSnapshot(tagged, nil, php, shortTags)
	if !matchesFull(t, opened, []*syntax.File{parse("a.php", `<? class A { public $p; function f(){ return 1; } function __get($n){} }`, shortTags)}, shortTags) {
		t.Fatal("a declaration change behind a short open tag rebuilt in full")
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

func TestSnapshotHas(t *testing.T) {
	f := syntax.ParseBest("a.php", []byte(`<?php echo 1;`), syntax.Options{})
	s := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	var none *ScanSnapshot
	if !s.Has("a.php") || s.Has("b.php") || none.Has("a.php") {
		t.Fatal("Has")
	}
}

// Declaration edits update incrementally to a full build's state: a key
// declared a second time and once again, an override added to and removed
// from a subclass, a parent class changed, a method made static.
func TestDeclarationEditsUpdateIncrementally(t *testing.T) {
	defer func(slack int) { queryCompactSlack = slack }(queryCompactSlack)
	queryCompactSlack = 0
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	const (
		helper = `<?php function decode($s){ return grapheme_strlen($s); }`
		base   = `<?php class Base { function m($s){ return grapheme_strlen($s); } static function s($s){ return grapheme_strlen($s); } } class Other { function m($s){ return 1; } }`
		child  = `<?php class Child extends Base { }`
		caller = `<?php function run($text){ for($i=0;$i<10;$i++){ decode(substr($text,0,$i)); (new Child())->m(substr($text,0,$i)); Child::s(substr($text,0,$i)); } }`
	)
	steps := []struct {
		name, path, src string
	}{
		{"a key declared twice", "other.php", `<?php function decode($s){ return 1; }`},
		{"a key declared once again", "other.php", `<?php `},
		{"an override added", "child.php", `<?php class Child extends Base { function m($s){ return 1; } }`},
		{"an override removed", "child.php", child},
		{"a parent changed", "child.php", `<?php class Child extends Other { }`},
		{"a parent restored", "child.php", child},
		{"a method no longer static", "base.php", strings.Replace(base, "static function s", "function s", 1)},
		{"a function removed", "helper.php", `<?php `},
	}
	sources := map[string]string{"helper.php": helper, "base.php": base, "child.php": child, "caller.php": caller, "other.php": `<?php `}
	paths := []string{"base.php", "caller.php", "child.php", "helper.php", "other.php"}
	files := func() []*syntax.File {
		var out []*syntax.File
		for _, path := range paths {
			out = append(out, parse(path, sources[path]))
		}
		return out
	}
	snapshot := BuildRetainedScanSnapshot(files(), nil, phpversion.PHP84, syntax.Options{})
	for _, step := range steps {
		before := fmt.Sprint(snapshot.retained.summaries["run"], snapshot.retained.edges["run"])
		sources[step.path] = step.src
		next := files()
		if !matchesFull(t, snapshot, next, syntax.Options{}) {
			t.Fatal(step.name, "rebuilt in full")
		}
		snapshot = snapshot.Update(next, nil, phpversion.PHP84, syntax.Options{})
		if after := fmt.Sprint(snapshot.retained.summaries["run"], snapshot.retained.edges["run"]); after == before {
			t.Fatal(step.name, "changed nothing the caller reads:", after)
		}
		live := map[int32]bool{}
		for _, ids := range snapshot.retained.asked {
			for _, id := range ids {
				live[id] = true
			}
		}
		if len(live) != len(snapshot.retained.queries) {
			t.Fatal(step.name, "kept questions no callable asks")
		}
	}
}

// The analysis reads the index only through the recorded questions of
// queries.go.
func TestIndexReadThroughQueries(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") || path == "queries.go" {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(src, []byte(".ix.")) {
			t.Errorf("%s reads the index without recording the question", path)
		}
	}
}

// A callable walked again after one edit keeps the questions its edges
// asked: a constructor declared by a later edit reaches its edges.
func TestAffectedCallableKeepsEdgeQuestions(t *testing.T) {
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	caller := parse("a.php", `<?php function k($text){ new Foo(); for($i=0;$i<10;$i++){ h(substr($text,0,$i)); } }`)
	files := func(helper, foo string) []*syntax.File {
		return []*syntax.File{caller, parse("h.php", helper), parse("foo.php", foo)}
	}
	const helper = `<?php function h($s){ return grapheme_strlen($s); }`
	snapshot := BuildRetainedScanSnapshot(files(helper, `<?php class Foo {}`), nil, phpversion.PHP84, syntax.Options{})
	for _, next := range [][]*syntax.File{
		files(`<?php function h($s){ /* edited */ return grapheme_strlen($s); }`, `<?php class Foo {}`),
		files(`<?php function h($s){ /* edited */ return grapheme_strlen($s); }`, `<?php class Foo { function __construct(){} }`),
	} {
		if !matchesFull(t, snapshot, next, syntax.Options{}) {
			t.Fatal("rebuilt in full")
		}
		snapshot = snapshot.Update(next, nil, phpversion.PHP84, syntax.Options{})
	}
	if !slices.Contains(snapshot.retained.edges["k"], "foo::__construct") {
		t.Fatal("the constructor declared later is not an edge", snapshot.retained.edges["k"])
	}
}

// The same files against an index answering otherwise, as after a file
// outside them declared a name, update the callables reading the answer.
func TestIndexChangeWithoutFileChangeUpdates(t *testing.T) {
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	files := []*syntax.File{parse("a.php", `<?php function run($text){ for($i=0;$i<10;$i++){ echo grapheme_strlen(substr($text,0,$i)); } }`)}
	ix := index.New(nil)
	ix.Add(index.Extract(files[0]))
	php := phpversion.PHP84
	base := BuildRetainedScanSnapshot(files, ix, php, syntax.Options{})
	if same := base.Update(files, ix, php, syntax.Options{}); same.retained != base.retained {
		t.Fatal("an unchanged index updated the view")
	}
	ix.Add(index.Extract(parse("outside.php", `<?php function grapheme_strlen($s){ return 1; }`)))
	got, full := base.Update(files, ix, php, syntax.Options{}), BuildRetainedScanSnapshot(files, ix, php, syntax.Options{})
	if !got.retained.incremental || retainedDump(got.retained) != retainedDump(full.retained) {
		t.Fatal("an index answering otherwise did not update the view to a full build's state")
	}
	if fmt.Sprint(full.Facts(files[0])) == fmt.Sprint(base.Facts(files[0])) {
		t.Fatal("the declaration outside changed no fact")
	}
}

// An update asks every question again: answers recorded against an index
// that did not hold the files' sources, as when a view is built before a
// buffer is indexed, are not carried over.
func TestUpdateAfterIndexCaughtUp(t *testing.T) {
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	const declaring = `<?php class A { function m1($s){ return 1; } function m2($s){ return grapheme_strlen($s); } }`
	caller := parse("caller.php", `<?php function caller($text){ for($i=0;$i<10;$i++){ (new A())->m2(substr($text,0,$i)); } }`)
	ix := index.New(nil)
	addDigested(ix, parse("a.php", `<?php class A { function m1($s){ return 1; } }`))
	addDigested(ix, caller)
	php := phpversion.PHP84
	base := BuildRetainedScanSnapshot([]*syntax.File{parse("a.php", declaring), caller}, ix, php, syntax.Options{})
	edited := parse("a.php", strings.Replace(declaring, "return 1;", "return 2;", 1))
	addDigested(ix, edited)
	next := []*syntax.File{edited, caller}
	got, full := base.Update(next, ix, php, syntax.Options{}), BuildRetainedScanSnapshot(next, ix, php, syntax.Options{})
	if a, b := retainedDump(got.retained), retainedDump(full.retained); a != b || !slices.Contains(full.retained.edges["caller"], "a::m2") {
		t.Fatalf("an update kept answers of an index behind its files:\n%s\n---\n%s", a, b)
	}
}

// A body edit bringing a declaration back under the declaration budget
// updates the callers of the callable it reveals.
func TestUpdateRevealingDeclaration(t *testing.T) {
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	caller := parse("b.php", `<?php function caller($text){ for($i=0;$i<10;$i++){ helper(substr($text,0,$i)); } }`)
	hidden := `<?php function big(){ ` + strings.Repeat("$x = 1;", 4500) + ` } function helper($s){ return grapheme_strlen($s); }`
	files := func(src string) []*syntax.File { return []*syntax.File{parse("a.php", src), caller} }
	ix := index.New(nil)
	for _, f := range files(hidden) {
		addDigested(ix, f)
	}
	php := phpversion.PHP84
	base := BuildRetainedScanSnapshot(files(hidden), ix, php, syntax.Options{})
	if slices.Contains(base.retained.declared["a.php"], "helper") {
		t.Fatal("helper is under the budget")
	}
	next := files(strings.Replace(hidden, strings.Repeat("$x = 1;", 4500), "$x = 1;", 1))
	addDigested(ix, next[0])
	got, full := base.Update(next, ix, php, syntax.Options{}), BuildRetainedScanSnapshot(next, ix, php, syntax.Options{})
	if a, b := retainedDump(got.retained), retainedDump(full.retained); a != b || !got.retained.incremental {
		t.Fatalf("a revealed declaration did not update incrementally to a full build's state:\n%s\n---\n%s", a, b)
	}
}

// addDigested indexes f with its digest, as an editor does.
func addDigested(ix *index.Index, f *syntax.File) {
	fs := index.Extract(f)
	fs.Digest = index.Digest(f)
	ix.Add(fs)
}

// With no file changed, an index answering a question of the passes run in
// full otherwise updates the view: here the split pass's, a namespaced
// function now shadowing the builtin.
func TestIndexChangeReachesFullPasses(t *testing.T) {
	parse := func(path, src string) *syntax.File { return syntax.ParseBest(path, []byte(src), syntax.Options{}) }
	files := []*syntax.File{parse("a.php", `<?php namespace App; function f(string $text,array $items){foreach($items as$item){$parts=explode(',',$text);echo count($parts);}}`)}
	ix := index.New(nil)
	ix.Add(index.Extract(files[0]))
	php := phpversion.PHP84
	base := BuildRetainedScanSnapshot(files, ix, php, syntax.Options{})
	if len(base.retained.global) == 0 {
		t.Fatal("the split pass recorded no question")
	}
	ix.Add(index.Extract(parse("outside.php", `<?php namespace App; function explode($d, $s){ return []; }`)))
	got, full := base.Update(files, ix, php, syntax.Options{}), BuildRetainedScanSnapshot(files, ix, php, syntax.Options{})
	if fmt.Sprint(got.Facts(files[0])) != fmt.Sprint(full.Facts(files[0])) || fmt.Sprint(full.Facts(files[0])) == fmt.Sprint(base.Facts(files[0])) {
		t.Fatal("the view did not follow an index answering the split pass otherwise", got.Facts(files[0]), full.Facts(files[0]))
	}
}

// The regex pass records its questions, subclasses included, and an edit
// changing their answers updates to a full build's state.
func TestRegexQuestionsRecorded(t *testing.T) {
	defer func(slack int) { queryCompactSlack = slack }(queryCompactSlack)
	queryCompactSlack = 0
	const source = `<?php class B{static function make($parts){$p='/';foreach($parts as$x){$p.='.*';}return $p.'/';}}abstract class ParentFilter{protected $patterns=[];function __construct($parts){$this->patterns[]=$this->toRegex($parts);}function accept($s){foreach($this->patterns as$p){preg_match($p,$s);}}abstract protected function toRegex($parts);}class ChildFilter extends ParentFilter{protected function toRegex($parts){return $parts?'/x/':B::make($parts);}}`
	parse := func(src string) []*syntax.File {
		return []*syntax.File{syntax.ParseBest("r.php", []byte(src), syntax.Options{})}
	}
	base := BuildRetainedScanSnapshot(parse(source), nil, phpversion.PHP84, syntax.Options{})
	subclasses := false
	for _, id := range base.retained.global {
		if q := base.retained.queries[id]; q.kind == querySubclasses && base.retained.answers[id].name != "" {
			subclasses = true
		}
	}
	if !subclasses {
		t.Fatal("the regex pass recorded no subclasses")
	}
	if !matchesFull(t, base, parse(strings.Replace(source, " extends ParentFilter", "", 1)), syntax.Options{}) {
		t.Fatal("rebuilt in full")
	}
}
