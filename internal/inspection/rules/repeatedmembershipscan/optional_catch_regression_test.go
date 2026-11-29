package repeatedmembershipscan

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestOptionalCatchBindingDoesNotCrashMembershipAnalysis(t *testing.T) {
	for _, binding := range []string{"", " $ignored"} {
		source := `<?php function visit(array $values,array $known){foreach($values as $value){try{if(in_array($value,$known,true)){echo $value;}}catch(\RuntimeException` + binding + `){}}}`
		engine, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP84, Only: []string{New().ID()}})
		if err != nil {
			t.Fatal(err)
		}
		parsed := syntax.ParseBest("optional-catch.php", []byte(source), syntax.Options{Version: phpversion.PHP84})
		if len(parsed.Errors) > 0 {
			t.Fatal(parsed.Errors)
		}
		result := engine.AnalyzeResult(parsed)
		for _, issue := range result.Incomplete {
			if issue.Reason == "rule-failure" {
				t.Fatalf("optional catch crashed rule: %+v", result)
			}
		}
		count := 0
		for _, finding := range result.Findings {
			if finding.Rule == "internal" {
				t.Fatal(finding)
			}
			if finding.Rule == New().ID() {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("binding %q: %+v", binding, result)
		}
	}
}
