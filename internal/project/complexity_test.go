package project

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/semantic/index"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/catalogue"
	"github.com/janalis/custos/internal/inspection/rules/growingcollectionsearch"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"

	"github.com/janalis/custos/internal/diagnostic"
)

func TestComplexityUsesReportedSources(t *testing.T) {
	p := &Project{}
	costs, _ := p.Complexity([]diagnostic.FileResult{
		{Path: "bad.php", Err: errors.New("unreadable")},
		{Path: "a.php", Src: []byte("<?php function scan(array $items) { foreach ($items as $item) { echo $item; } }")},
	})
	if len(costs) != 1 || costs[0].Path != "a.php" || costs[0].Rule != "ComplexityEstimate" {
		t.Fatalf("costs: %+v", costs)
	}
}

func TestComplexityComposesConfiguredScopeOnly(t *testing.T) {
	dir := t.TempDir()
	dependency := filepath.Join(dir, "dep.php")
	if err := os.WriteFile(dependency, []byte(`<?php function helper(array $items) { foreach($items as $item) { echo $item; } }`), 0o600); err != nil {
		t.Fatal(err)
	}
	caller := filepath.Join(dir, "caller.php")
	src := []byte(`<?php function caller(array $items) { helper($items); }`)
	p := &Project{Options: Options{Scope: []string{dir}}}
	got, issues := p.Complexity([]diagnostic.FileResult{{Path: caller, Src: src}})
	if len(got) != 1 || len(issues) != 0 || !strings.Contains(got[0].Message, "time O(n1)") {
		t.Fatalf("%+v", got)
	}
	p.Options.Scope = []string{filepath.Join(dir, "missing")}
	got, issues = p.Complexity([]diagnostic.FileResult{{Path: caller, Src: src}})
	if len(got) != 1 || len(issues) != 1 || !strings.Contains(got[0].Message, "incomplete project scope") {
		t.Fatalf("%+v", got)
	}
}

func TestComplexityScopeBounds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.php")
	if err := os.WriteFile(path, []byte(`<?php function f() {}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, limit := range []struct{ files, bytes int }{{0, 1000}, {10, 0}} {
		if _, incomplete := complexityScope([]string{dir}, nil, nil, syntax.Options{}, limit.files, limit.bytes); !incomplete {
			t.Fatal("accepted exceeded budget")
		}
	}
	got, incomplete := complexityScope([]string{dir}, nil, map[string]bool{path: true}, syntax.Options{}, 10, 1000)
	if incomplete || len(got) != 0 {
		t.Fatal("requested file loaded twice")
	}
	if err := os.WriteFile(path, []byte(`<?php function`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, incomplete := complexityScope([]string{dir}, nil, nil, syntax.Options{}, 10, 1000); !incomplete {
		t.Fatal("accepted malformed dependency")
	}
}

func TestComplexityScopeReadRace(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.php"), []byte("<?php"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := complexityReadSource
	t.Cleanup(func() { complexityReadSource = old })
	complexityReadSource = func(string) ([]byte, error) { return nil, errors.New("source removed") }
	if _, incomplete := complexityScope([]string{dir}, nil, nil, syntax.Options{}, 10, 1000); !incomplete {
		t.Fatal("read failure treated as complete")
	}
}

func TestComplexityMixedMembershipFamiliesPreserveProjectFixPipeline(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "mixed.php")
	const src = `<?php function mixed(array $xs,array $left,array $right){$out=[];foreach($xs as $x){echo in_array($x,$left,true);if(in_array($x,$right,true)){$out[]=$x;}}return $out;}`
	writeFile(t, path, src)
	p, err := Open(catalogue.All(), Options{Root: root, Paths: []string{path}, AllowRiskyFixes: true, Parse: syntax.Options{Version: phpversion.PHP80}, Analysis: analysis.Config{PHP: phpversion.PHP80, Only: []string{"RepeatedMembershipScan", "RepeatedMembershipFilter"}}})
	if err != nil {
		t.Fatal(err)
	}
	prepared := p.PrepareFixes()
	if len(prepared) != 1 || prepared[0].Err != nil || prepared[0].Applied == 0 {
		t.Fatalf("%+v", prepared)
	}
	out := prepared[0].Output
	parsed := syntax.ParseBest(path, out, syntax.Options{Version: phpversion.PHP80})
	if len(parsed.Errors) > 0 {
		t.Fatalf("%s %v", out, parsed.Errors)
	}
	if !strings.Contains(string(out), "in_array($x,$right,true)") {
		t.Fatalf("other-family predicate should remain conservative: %s", out)
	}
	findings := p.Engine.Analyze(parsed)
	if len(findings) != 1 || findings[0].Rule != "RepeatedMembershipFilter" || len(findings[0].Fixes) != 0 {
		t.Fatalf("remaining findings: %+v output %s", findings, out)
	}
	stable := prepareFixes(p.Engine, []string{path}, [][]byte{out}, p.Options.Parse, true)
	if len(stable) != 1 || stable[0].Err != nil || stable[0].Applied != 0 || len(stable[0].Output) != 0 {
		t.Fatalf("unstable second application %+v", stable)
	}
	if disk, err := os.ReadFile(path); err != nil || string(disk) != src {
		t.Fatalf("prepare changed disk: %v %s", err, disk)
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	invoke := `echo serialize(mixed([0,1,'1',2,3,'x'],[1,2,'x'],[0,'1',3]));`
	before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php ")+invoke).CombinedOutput()
	if err != nil {
		t.Fatalf("original %v %s", err, before)
	}
	after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(out), "<?php ")+invoke).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("original %s fixed %s %v", before, after, err)
	}
}

func TestComplexityScopeSkipsOversizedFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.php"), `<?php function a() {}`)
	writeFile(t, filepath.Join(dir, "b.php"), `<?php function b() {}`)
	writeFile(t, filepath.Join(dir, "c.php"), `<?php function c() {}`)
	old := complexityStatSize
	t.Cleanup(func() { complexityStatSize = old })
	complexityStatSize = func(path string) int {
		if filepath.Base(path) == "b.php" {
			return syntax.MaxFileSize + 1
		}
		return old(path)
	}
	got, incomplete := complexityScope([]string{dir}, nil, nil, syntax.Options{}, 10, 1000)
	if !incomplete || len(got) != 2 || filepath.Base(got[0].Path) != "a.php" || filepath.Base(got[1].Path) != "c.php" {
		t.Fatalf("incomplete=%v %d files", incomplete, len(got))
	}
	if complexityStatSize(filepath.Join(dir, "missing.php")) != 0 {
		t.Fatal("missing file sized")
	}
}

func TestComplexityScopeByteBudgetIsDeterministic(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.php", "b.php", "c.php"} {
		writeFile(t, filepath.Join(dir, name), `<?php function `+strings.TrimSuffix(name, ".php")+`() {}`)
	}
	for range 20 {
		got, incomplete := complexityScope([]string{dir}, nil, nil, syntax.Options{}, 10, 45)
		if !incomplete || len(got) != 2 || filepath.Base(got[1].Path) != "b.php" {
			t.Fatalf("incomplete=%v %d files", incomplete, len(got))
		}
	}
}

func TestComplexityScopeIncompleteReachesRules(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "broken.php"), `<?php function`)
	src := []byte(`<?php function f(array $a) {}`)
	loaded := LoadComplexityScope([]string{dir}, nil, map[string][]byte{filepath.Join(dir, "f.php"): src}, nil, syntax.Options{}, nil, phpversion.PHP84)
	if !loaded.Snapshot().IncompleteScope() || !loaded.incomplete {
		t.Fatal("truncated scope published as complete")
	}
	if complete := LoadComplexityScope(nil, nil, map[string][]byte{"f.php": src}, nil, syntax.Options{}, nil, phpversion.PHP84); complete.Snapshot().IncompleteScope() {
		t.Fatal("complete scope marked incomplete")
	}
}

func TestComplexityReusesAnalyzedScope(t *testing.T) {
	dir := t.TempDir()
	helper := filepath.Join(dir, "helper.php")
	writeFile(t, helper, `<?php function helper(array $items) { foreach($items as $item) { echo $item; } }`)
	caller := filepath.Join(dir, "caller.php")
	src := `<?php function caller(array $items) { helper($items); }`
	writeFile(t, caller, src)
	p, err := Open(catalogue.All(), Options{Root: dir, Paths: []string{caller}, Scope: []string{dir}, Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"GrowingCollectionSearch"}, EnableAll: true}})
	if err != nil {
		t.Fatal(err)
	}
	results := p.AnalyzeReport()
	if p.complexityScope == nil || !p.complexityScope.covers(map[string][]byte{caller: []byte(src)}) {
		t.Fatal("analysis did not publish its scope")
	}
	// The dependency changes on disk after analysis: estimates keep the bytes
	// the rules saw.
	writeFile(t, helper, `<?php function helper(array $items) { foreach($items as $a) { foreach($items as $b) {} } }`)
	got, issues := p.Complexity(results)
	if len(got) != 1 || len(issues) != 0 || !strings.Contains(got[0].Message, "time O(n1);") {
		t.Fatalf("%+v %+v", got, issues)
	}
	if p.complexityScope.covers(map[string][]byte{caller: []byte("<?php changed")}) || p.complexityScope.covers(map[string][]byte{"other.php": nil}) {
		t.Fatal("covers accepted different bytes")
	}
}

func TestComplexityDoesNotReloadUnreadableRequestedFile(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.php")
	writeFile(t, bad, `<?php function`)
	p := &Project{Options: Options{Scope: []string{dir}}}
	_, issues := p.Complexity([]diagnostic.FileResult{
		{Path: bad, Err: errors.New("unreadable")},
		{Path: filepath.Join(dir, "a.php"), Src: []byte(`<?php function f() {}`)},
	})
	if len(issues) != 0 {
		t.Fatalf("unreadable requested file voided the scope: %+v", issues)
	}
}

func TestComplexityParserCrashMarksScopeIncomplete(t *testing.T) {
	old := complexityParse
	t.Cleanup(func() { complexityParse = old })
	complexityParse = func(path string, src []byte, opt syntax.Options) *syntax.File {
		if path == "crash.php" {
			panic("parser bug")
		}
		return old(path, src, opt)
	}
	loaded := LoadComplexityScope(nil, nil, map[string][]byte{"crash.php": []byte("<?php"), "ok.php": []byte("<?php function f() {}")}, nil, syntax.Options{}, nil, phpversion.PHP84)
	if !loaded.incomplete || len(loaded.files) != 1 || loaded.files[0].Path != "ok.php" {
		t.Fatalf("incomplete=%v files=%d", loaded.incomplete, len(loaded.files))
	}
}

func TestAnalysisDoesNotReloadUnreadableRequestedFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads unreadable files")
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.php")
	writeFile(t, bad, `<?php function g(array $a) {}`)
	if err := os.Chmod(bad, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(bad, 0o600) })
	good := filepath.Join(dir, "good.php")
	writeFile(t, good, `<?php function f(array $a) { foreach ($a as $v) {} }`)
	p, err := Open(catalogue.All(), Options{Root: dir, Paths: []string{dir}, Scope: []string{dir}, Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"GrowingCollectionSearch"}, EnableAll: true}})
	if err != nil {
		t.Fatal(err)
	}
	results := p.AnalyzeReport()
	if p.complexityScope == nil || p.complexityScope.incomplete {
		t.Fatal("unreadable requested file voided the analyzed scope")
	}
	got, issues := p.Complexity(results)
	if len(issues) != 0 || len(got) != 1 || !strings.Contains(got[0].Message, "time O(n1);") {
		t.Fatalf("%+v %+v", got, issues)
	}
}

func TestComplexityReusesScopeBesideRequestedNonPHPFiles(t *testing.T) {
	dir := t.TempDir()
	manifest := filepath.Join(dir, "composer.json")
	writeFile(t, manifest, `{"require": {}}`)
	helper := filepath.Join(dir, "helper.php")
	writeFile(t, helper, `<?php function helper(array $items) { foreach($items as $item) { echo $item; } }`)
	caller := filepath.Join(dir, "caller.php")
	writeFile(t, caller, `<?php function caller(array $items) { helper($items); }`)
	p, err := Open(catalogue.All(), Options{Root: dir, Paths: []string{caller, manifest}, Scope: []string{dir}, Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"GrowingCollectionSearch", "SecurityAdvisories"}, EnableAll: true}})
	if err != nil {
		t.Fatal(err)
	}
	results := p.AnalyzeReport()
	if len(results) != 2 {
		t.Fatalf("%+v", results)
	}
	// A reload would read the edited helper: estimates keep the analyzed one.
	writeFile(t, helper, `<?php function helper(array $items) { foreach($items as $a) { foreach($items as $b) {} } }`)
	got, issues := p.Complexity(results)
	if len(issues) != 0 || len(got) != 1 || !strings.Contains(got[0].Message, "time O(n1);") {
		t.Fatalf("%+v %+v", got, issues)
	}
}

// An MCP snapshot bounds and checks its complexity scope as a command-line
// run does: a malformed dependency or an exceeded budget is a gap, not
// silently missing facts.
func TestSnapshotComplexityScopeMatchesCommandLine(t *testing.T) {
	analyze := func(t *testing.T, files map[string]string) []diagnostic.AnalysisIssue {
		t.Helper()
		dir := t.TempDir()
		files["custos.json"] = `{"php":"8.4","paths":["src"],"rules":{"GrowingCollectionSearch":{"enabled":true}}}`
		for name, text := range files {
			writeFile(t, filepath.Join(dir, name), text)
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{growingcollectionsearch.New()}, []string{"src/a.php"}, nil)
		if err != nil || len(s.Results) != 1 {
			t.Fatal(s, err)
		}
		return s.Results[0].Incomplete
	}
	scoped := func(issues []diagnostic.AnalysisIssue) bool {
		for _, issue := range issues {
			if issue.Reason == "complexity-scope" {
				return true
			}
		}
		return false
	}
	scan := `<?php function f(array $xs, array $ys) { foreach ($xs as $x) { if (in_array($x, $ys, true)) { echo $x; } } }`
	if issues := analyze(t, map[string]string{"src/a.php": scan, "src/b.php": `<?php function b() {}`}); scoped(issues) {
		t.Fatal("complete scope reported incomplete", issues)
	}
	if issues := analyze(t, map[string]string{"src/a.php": scan, "src/broken.php": `<?php function`}); !scoped(issues) {
		t.Fatal("malformed dependency left the scope complete", issues)
	}
	defer func(files int) { complexityMaxFiles = files }(complexityMaxFiles)
	complexityMaxFiles = 1
	if issues := analyze(t, map[string]string{"src/a.php": scan, "src/b.php": `<?php function b() {}`, "src/c.php": `<?php function c() {}`}); !scoped(issues) {
		t.Fatal("exceeded file budget left the scope complete", issues)
	}
}

// Indexing vendor declarations next to the captured files must not reorder
// the captured list the complexity scope is split from.
func TestSnapshotComplexityScopeKeepsAnalyzedFileBesideVendor(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"custos.json":   `{"php":"8.4","paths":["src"],"rules":{"GrowingCollectionSearch":{"enabled":true}}}`,
		"composer.json": `{"config":{"vendor-dir":"deps"}}`,
		"deps/v.php":    `<?php function vendor_function() {}`,
		"src/a.php":     `<?php function a() {}`,
		"src/b.php":     `<?php function b() {}`,
		"src/c.php":     `<?php function f($items){$a=[];foreach($items as $v){$a[]=1;in_array('x',$a,true);}}`,
	} {
		writeFile(t, filepath.Join(dir, name), text)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{growingcollectionsearch.New()}, []string{"src/c.php"}, nil)
	if err != nil || len(s.Results) != 1 {
		t.Fatal(s, err)
	}
	if got := s.Results[0]; len(got.Findings) != 1 || len(got.Incomplete) != 0 {
		t.Fatalf("findings %+v, incomplete %+v", got.Findings, got.Incomplete)
	}
}

// An editor update gives the facts of a full build: incrementally after a
// body edit, and in full without an index or when an open buffer declares a
// name another file declares too.
func TestUpdateScanCostsMatchesFullBuild(t *testing.T) {
	dir := t.TempDir()
	caller := filepath.Join(dir, "caller.php")
	writeFile(t, filepath.Join(dir, "helper.php"), `<?php function decode(string $text){return \mb_strlen($text);}`)
	writeFile(t, filepath.Join(dir, "twin.php"), `<?php function twin(){}`)
	src := []byte(`<?php function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo decode(substr($text,0,$cursor));}}`)
	php := phpversion.PHP84
	// Indexed as the editor does: with each file's digest, so that the
	// index holds the open buffers.
	add := func(ix *index.Index, path string, text []byte) {
		f := syntax.ParseBest(path, text, syntax.Options{})
		fs := index.Extract(f)
		fs.Digest = index.Digest(f)
		ix.Add(fs)
	}
	indexed := func(sources map[string][]byte) *index.Index {
		ix := index.New(nil)
		for _, path := range []string{filepath.Join(dir, "helper.php"), filepath.Join(dir, "twin.php")} {
			disk, _ := os.ReadFile(path)
			add(ix, path, disk)
		}
		for path, text := range sources {
			add(ix, path, text)
		}
		return ix
	}
	sources := map[string][]byte{caller: src}
	ix := indexed(sources)
	prev := UpdateScanCosts(nil, []string{dir}, nil, sources, syntax.Options{}, ix, php)
	for name, next := range map[string]map[string][]byte{
		"body edit": {caller: append([]byte(`<?php /* edited */`), src[5:]...)},
		"twin":      {caller: append(append([]byte(nil), src...), "\nfunction twin(){}"...)},
	} {
		ix := indexed(next)
		got := UpdateScanCosts(prev, []string{dir}, nil, next, syntax.Options{}, ix, php)
		full := BuildScanCosts([]string{dir}, nil, next, syntax.Options{}, ix, php)
		f := syntax.ParseBest(caller, next[caller], syntax.Options{})
		if fmt.Sprint(got.Facts(f)) != fmt.Sprint(full.Facts(f)) || len(full.Facts(f)) == 0 {
			t.Fatal(name, got.Facts(f), full.Facts(f))
		}
	}
	f := syntax.ParseBest(caller, src, syntax.Options{})
	if got, full := UpdateScanCosts(prev, []string{dir}, nil, sources, syntax.Options{}, nil, php), BuildScanCosts([]string{dir}, nil, sources, syntax.Options{}, nil, php); fmt.Sprint(got.Facts(f)) != fmt.Sprint(full.Facts(f)) {
		t.Fatal("without an index", got.Facts(f), full.Facts(f))
	}
}

// A dependency changed on disk whose names another file declares too gets
// index answers that depend on the order files were indexed in: the update
// builds in full, and matches a full build.
func TestUpdateScanCostsDuplicateDependency(t *testing.T) {
	dir := t.TempDir()
	caller, dup := filepath.Join(dir, "caller.php"), filepath.Join(dir, "dup.php")
	writeFile(t, filepath.Join(dir, "twin.php"), `<?php function twin($s){ return \mb_strlen($s); }`)
	writeFile(t, dup, `<?php function twin($s){ return \mb_strlen($s); }`)
	src := []byte(`<?php function walk(string $text){for($c=0;$c<strlen($text);$c++){echo twin(substr($text,0,$c));}}`)
	php := phpversion.PHP84
	indexed := func() *index.Index {
		ix := index.New(nil)
		for _, path := range []string{filepath.Join(dir, "twin.php"), dup} {
			disk, _ := os.ReadFile(path)
			f := syntax.ParseBest(path, disk, syntax.Options{})
			fs := index.Extract(f)
			fs.Digest = index.Digest(f)
			ix.Add(fs)
		}
		f := syntax.ParseBest(caller, src, syntax.Options{})
		fs := index.Extract(f)
		fs.Digest = index.Digest(f)
		ix.Add(fs)
		return ix
	}
	sources := map[string][]byte{caller: src}
	prev := UpdateScanCosts(nil, []string{dir}, nil, sources, syntax.Options{}, indexed(), php)
	writeFile(t, dup, `<?php function twin($s){ /* edited */ return \mb_strlen($s); }`)
	ix := indexed()
	got, full := UpdateScanCosts(prev, []string{dir}, nil, sources, syntax.Options{}, ix, php), BuildScanCosts([]string{dir}, nil, sources, syntax.Options{}, ix, php)
	f := syntax.ParseBest(caller, src, syntax.Options{})
	if fmt.Sprint(got.Facts(f), got.Unknown(f)) != fmt.Sprint(full.Facts(f), full.Unknown(f)) {
		t.Fatal(got.Facts(f), full.Facts(f))
	}
}
