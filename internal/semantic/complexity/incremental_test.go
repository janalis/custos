package complexity

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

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
	retained := BuildRetainedScanSnapshot([]*syntax.File{a, b}, nil, php)
	if retained.retained == nil || BuildScanSnapshot([]*syntax.File{a, b}, nil, php).retained != nil {
		t.Fatal("retention")
	}
	if same := retained.WithIncompleteScope().Update([]*syntax.File{parse("a.php", callerSrc), parse("b.php", helperSrc)}, nil, php); same.retained != retained.retained || same.IncompleteScope() {
		t.Fatal("an unchanged project rebuilt, or kept the earlier scope's completeness")
	}
	incremental := func(s *ScanSnapshot) bool { return s.retained.incremental }
	edited := parse("a.php", `<?php function a($s){for($p=0;$p<10;$p++){echo 1;b(substr($s,0,$p));}}`)
	if got := retained.Update([]*syntax.File{edited, parse("b.php", helperSrc)}, nil, php); !incremental(got) || len(got.Facts(edited)) != 1 {
		t.Fatal("an edited body did not update incrementally")
	}
	fresh := func() []*syntax.File {
		return []*syntax.File{parse("a.php", `<?php function a($s){echo 2;}`), parse("b.php", helperSrc)}
	}
	for name, got := range map[string]*ScanSnapshot{
		"no retained state": BuildScanSnapshot([]*syntax.File{a, b}, nil, php).Update(fresh(), nil, php),
		"nil snapshot":      (*ScanSnapshot)(nil).Update(fresh(), nil, php),
		"other version":     retained.Update(fresh(), nil, phpversion.PHP80),
		"other file count":  retained.Update(fresh()[:1], nil, php),
		"other order":       retained.Update([]*syntax.File{fresh()[1], fresh()[0]}, nil, php),
		"unknown file":      retained.Update([]*syntax.File{fresh()[0], parse("c.php", helperSrc)}, nil, php),
		"new declaration":   retained.Update([]*syntax.File{parse("a.php", `<?php function a($s){} function z(){}`), parse("b.php", helperSrc)}, nil, php),
	} {
		if got.retained == nil || incremental(got) {
			t.Fatal(name, "was not rebuilt in full")
		}
	}
	// A body past the declaration budget hides the declarations after it:
	// the update matches a full build of the files.
	small := parse("a.php", `<?php function a($s){} function late(){}`)
	base := BuildRetainedScanSnapshot([]*syntax.File{small, b}, nil, php)
	large := []*syntax.File{parse("a.php", `<?php function a($s){`+strings.Repeat("echo 1;", 9000)+`} function late(){}`), parse("b.php", helperSrc)}
	if got, full := base.Update(large, nil, php), BuildRetainedScanSnapshot(large, nil, php); incremental(got) || retainedDump(got.retained) != retainedDump(full.retained) || got.retained.counts["late"] != 0 {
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
	base := BuildRetainedScanSnapshot(files(nil), nil, php)
	if !base.retained.walkOverflow["huge"] || base.retained.early["huge"] == 0 || len(base.retained.appends["push"]) == 0 || len(base.retained.scanFacts["suffix.php"]) == 0 {
		t.Fatal("fixture does not exercise retained state", base.retained.walkOverflow, base.retained.early)
	}
	for _, over := range []map[string]string{
		{"edit.php": `<?php function edit($s){ echo 1; return strlen($s); }`},
		{"huge.php": strings.Replace(huge, "$x = 1;", "$x = 2;", 1)},
		{"shape.php": strings.Replace(sources["shape.php"], "return 1;", "return 2;", 1)},
	} {
		next := files(over)
		got, full := base.Update(next, nil, php), BuildRetainedScanSnapshot(next, nil, php)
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
	snapshot := BuildRetainedScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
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
