package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestOptionalCatchBindingHasNoWriteEffect(t *testing.T) {
	for _, binding := range []string{"", " $error"} {
		source := `<?php function probe(array $items){$lookup=[1,2];foreach($items as $item){try{$out[]=array_keys($lookup);}catch(\RuntimeException` + binding + `){}}}`
		e, err := analysis.NewEngine([]analysis.Rule{invariantProbe{family: "keys"}}, analysis.Config{PHP: phpversion.PHP84, Only: []string{"LoopInvariantArrayKeys"}})
		if err != nil {
			t.Fatal(err)
		}
		result := e.AnalyzeResult(syntax.ParseBest("optional-catch.php", []byte(source), syntax.Options{Version: phpversion.PHP84}))
		if len(result.Findings) != 1 || result.Findings[0].Rule != "LoopInvariantArrayKeys" {
			t.Fatalf("%q: %+v", binding, result)
		}
		for _, issue := range result.Incomplete {
			if issue.Reason == "rule-failure" {
				t.Fatal(issue)
			}
		}
	}
}
