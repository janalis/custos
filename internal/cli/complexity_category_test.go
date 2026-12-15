package cli

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/project"
)

// This migration oracle changes only when the approved Complexity catalogue changes.
func TestComplexityCategoryPreservesPreviousSelection(t *testing.T) {
	raw, err := os.ReadFile("testdata/complexity-rule-ids.json")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	facts, err := meta.All()
	if err != nil {
		t.Fatal(err)
	}
	rules := make([]analysis.Rule, 0, len(facts))
	groups := []string{}
	for _, fact := range facts {
		rules = append(rules, complexitySelectionRule(fact.ID))
		if fact.Group == "Complexity" {
			groups = append(groups, fact.ID)
		}
	}
	got := []string{}
	for _, rule := range project.ComplexityRules(rules, nil) {
		got = append(got, rule.ID())
	}
	sort.Strings(got)
	sort.Strings(groups)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("selection changed: got%v want%v", got, want)
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("metadata category changed: got%v want%v", groups, want)
	}
}

func TestComplexityCategoryIgnoresDefaultsAndUnrelatedGroups(t *testing.T) {
	complexity, ok := meta.Lookup("RepeatedMembershipScan")
	if !ok || complexity.Group != "Complexity" || complexity.EnabledByDefault {
		t.Fatal("fixture must be default-disabled Complexity rule")
	}
	performance, ok := meta.Lookup("ArrayPushMissUse")
	if !ok || performance.Group != "Performance" || !performance.EnabledByDefault {
		t.Fatal("fixture must be default-enabled unrelated Performance rule")
	}
	enabled, disabled := true, false
	rules := []analysis.Rule{complexitySelectionRule(performance.ID), complexitySelectionRule(complexity.ID), complexitySelectionRule("UnknownCategoryRule")}
	got := project.ComplexityRules(rules, map[string]analysis.RuleConfig{performance.ID: {Enabled: &enabled}})
	if len(got) != 1 || got[0].ID() != complexity.ID {
		t.Fatalf("category/default selection: %+v", got)
	}
	if got := project.ComplexityRules(rules, map[string]analysis.RuleConfig{complexity.ID: {Enabled: &disabled}, performance.ID: {Enabled: &enabled}}); len(got) != 0 {
		t.Fatalf("explicit disable ignored: %+v", got)
	}
}
