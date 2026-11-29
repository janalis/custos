package project

import (
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/growingstateserialization"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestRegexGrowthRegressionCapturedHelperExclusionInvalidatesCache(t *testing.T) {
	root := t.TempDir()
	caller := filepath.Join(root, "caller.php")
	helper := filepath.Join(root, "helper.php")
	writeFile(t, caller, `<?php namespace Review; function collect(array $items){$state=[];foreach($items as $item){$state['notes'][]=$item;echo digest($state);}}`)
	writeFile(t, helper, `<?php namespace Review; function digest(array $state){return serialize($state);}`)
	p, err := Open([]analysis.Rule{growingstateserialization.New()}, Options{Root: root, Paths: []string{caller}, Scope: []string{root}, Cache: t.TempDir(), Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"GrowingStateSerialization"}}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(want int) {
		t.Helper()
		results := p.AnalyzeReport()
		count := 0
		for _, result := range results {
			if result.Err != nil {
				t.Fatal(result.Err)
			}
			for _, finding := range result.Findings {
				if finding.Rule == "GrowingStateSerialization" {
					count++
					if len(finding.Fixes) > 0 {
						t.Fatal("conditional cost diagnostic offered fix")
					}
				}
			}
		}
		if count != want {
			t.Fatalf("want %d growth findings, got %d: %+v", want, count, results)
		}
	}
	check(1)
	check(1)
	writeFile(t, helper, `<?php namespace Review; function digest(array $state){unset($state['notes']);return serialize($state);}`)
	check(0)
	check(0)
	writeFile(t, helper, `<?php namespace Review; function digest(array $state){return serialize($state);}`)
	check(1)
}
