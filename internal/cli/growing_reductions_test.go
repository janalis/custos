package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/project"
)

func TestGrowingReductionsComplexitySelection(t *testing.T) {
	for _, id := range []string{"GrowingCollectionAggregate", "GrowingCollectionJoin", "GrowingCollectionDeduplication"} {
		rules := []analysis.Rule{complexitySelectionRule(id), complexitySelectionRule("Unrelated")}
		selected := project.ComplexityRules(rules, nil)
		if len(selected) != 1 || selected[0].ID() != id {
			t.Fatalf("missing %s: %+v", id, selected)
		}
		enabled := true
		if got := project.ComplexityRules(rules, map[string]analysis.RuleConfig{id: {Enabled: &enabled}}); len(got) != 1 {
			t.Fatalf("enabled %s omitted", id)
		}
		enabled = false
		if got := project.ComplexityRules(rules, map[string]analysis.RuleConfig{id: {Enabled: &enabled}}); len(got) != 0 {
			t.Fatalf("disabled %s selected", id)
		}
	}
}

func TestGrowingReductionsCLIUnifiedFindings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reductions.php")
	source := `<?php
 function totals(array $items){$a=[];foreach($items as$v){if(is_int($v)){$a[]=$v;echo array_sum($a);}}}
 function render(array $items){$a=[];foreach($items as$v){if(is_string($v)){$a[]=$v;echo implode(',',$a);}}}
 function distinct(array $items){$a=[];foreach($items as$v){if(is_string($v)){$a[]=$v;echo count(array_unique($a));}}}
 `
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"", "--all", "--complexity"} {
		args := []string{"analyse", "--no-cache", "--format", "json", "--fail-on", "never"}
		expected := 0
		if mode != "" {
			args = append(args, mode)
			expected = 1
		}
		args = append(args, path)
		code, out, stderr := runCLI(t, args...)
		if code != 0 {
			t.Fatalf("exit%d %s", code, stderr)
		}
		var report struct {
			Findings []struct {
				Rule    string
				Fixable bool
			}
		}
		if err := json.Unmarshal([]byte(out), &report); err != nil {
			t.Fatal(err)
		}
		want := map[string]int{"GrowingCollectionAggregate": 0, "GrowingCollectionJoin": 0, "GrowingCollectionDeduplication": 0}
		for _, finding := range report.Findings {
			if _, ok := want[finding.Rule]; ok {
				want[finding.Rule]++
				if finding.Fixable {
					t.Fatal("reduction diagnostic offered fix")
				}
			}
		}
		for id, count := range want {
			if count != expected {
				t.Fatalf("%s count%d: %s", id, count, out)
			}
		}
	}
}
