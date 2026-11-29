package project

import (
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/growingstringrescan"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestGrowingConsumersHelperRevisionInvalidatesCache(t *testing.T) {
	root := t.TempDir()
	caller := filepath.Join(root, "caller.php")
	helper := filepath.Join(root, "helper.php")
	writeFile(t, caller, `<?php namespace Review; function collect(array $items){$state='';foreach($items as $item){$state.='x';echo digest($state);}}`)
	writeFile(t, helper, `<?php namespace Review; function digest(string $state){return strpos($state,'needle');}`)
	p, err := Open([]analysis.Rule{growingstringrescan.New()}, Options{Root: root, Paths: []string{caller}, Scope: []string{root}, Cache: t.TempDir(), Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"GrowingStringRescan"}}})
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
				if finding.Rule == "GrowingStringRescan" {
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
	writeFile(t, helper, `<?php namespace Review; function digest(string $state){return strlen($state);}`)
	check(0)
	check(0)
	writeFile(t, helper, `<?php namespace Review; function digest(string $state){return strpos($state,'needle');}`)
	check(1)
}
