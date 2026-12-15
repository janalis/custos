package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/project"
)

func TestInvariantJoinFilterComplexitySelection(t *testing.T) {
	for _, id := range []string{"LoopInvariantCollectionJoin", "LoopInvariantCollectionFilter", "LoopInvariantStringReplacement"} {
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

func TestInvariantJoinFilterCLIUnifiedFindings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "search-transform.php")
	source := `<?php
 function joinRows(array $items){$values=['x'];foreach($items as$v){echo implode(',',$values);}}
 function filterRows(array $items){$values=[1,'x'];foreach($items as$v){echo count(array_filter($values));}}
 function replaceRows(string $text,array $items){foreach($items as$v){echo str_replace('x','y',$text);}}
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
		counts := map[string]int{"LoopInvariantCollectionJoin": 0, "LoopInvariantCollectionFilter": 0, "LoopInvariantStringReplacement": 0}
		for _, f := range report.Findings {
			if _, ok := counts[f.Rule]; ok {
				counts[f.Rule]++
				if f.Fixable {
					t.Fatal("diagnostic offered fix")
				}
			}
		}
		for id, count := range counts {
			if count != expected {
				t.Fatalf("%s %s want%d got%d: %s", mode, id, expected, count, out)
			}
		}
	}
}
