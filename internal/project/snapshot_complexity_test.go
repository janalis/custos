package project

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/growingcollectionsearch"
	"github.com/janalis/custos/internal/inspection/rules/nestednotoperators"
)

// A snapshot taken WithComplexity checks the Complexity rules alone, as
// --complexity does, and estimates the analyzed callables; without it,
// neither.
func TestSnapshotWithComplexity(t *testing.T) {
	build := func(t *testing.T, config string, opts ...SnapshotOption) *Snapshot {
		t.Helper()
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "custos.json"), config)
		writeFile(t, filepath.Join(dir, "src/a.php"), `<?php function f($items){$a=[];foreach($items as $v){$a[]=1;in_array('x',$a,true);echo !!!$v;}}`)
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { root.Close() })
		s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{growingcollectionsearch.New(), nestednotoperators.New()}, []string{"src/a.php"}, nil, opts...)
		if err != nil || len(s.Results) != 1 {
			t.Fatal(s, err)
		}
		return s
	}
	rules := func(s *Snapshot) []string {
		var ids []string
		for _, f := range s.Results[0].Findings {
			ids = append(ids, f.Rule)
		}
		return ids
	}
	const config = `{"php":"8.4","paths":["src"]}`
	plain := build(t, config)
	if got := rules(plain); len(got) != 1 || got[0] != "NestedNotOperators" {
		t.Fatalf("plain run: %v", got)
	}
	if estimates, issues := plain.Estimates(); estimates != nil || issues != nil {
		t.Fatalf("plain run estimated %v, %v", estimates, issues)
	}
	complex := build(t, config, WithComplexity(true))
	if got := rules(complex); len(got) != 1 || got[0] != "GrowingCollectionSearch" {
		t.Fatalf("complexity run: %v", got)
	}
	estimates, issues := complex.Estimates()
	if len(estimates) != 1 || estimates[0].Rule != "ComplexityEstimate" || estimates[0].Span.End <= estimates[0].Span.Start || len(issues) != 0 {
		t.Fatalf("estimates %+v, issues %+v", estimates, issues)
	}
	// Explicitly disabled, the rule stays off; the estimates remain.
	off := build(t, `{"php":"8.4","paths":["src"],"rules":{"GrowingCollectionSearch":{"enabled":false}}}`, WithComplexity(true))
	if got := rules(off); len(got) != 0 {
		t.Fatalf("disabled rule ran: %v", got)
	}
	if estimates, _ := off.Estimates(); len(estimates) != 1 {
		t.Fatalf("estimates without rules: %+v", estimates)
	}
}
