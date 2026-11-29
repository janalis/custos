package project

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/catalogue"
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
	got, incomplete := complexityScope([]string{dir}, nil, map[string][]byte{path: nil}, syntax.Options{}, 10, 1000)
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
