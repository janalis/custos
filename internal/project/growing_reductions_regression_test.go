package project

import (
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/growingcollectionaggregate"
	"github.com/janalis/custos/internal/inspection/rules/growingcollectiondeduplication"
	"github.com/janalis/custos/internal/inspection/rules/growingcollectionjoin"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestGrowingReductionsHelperRevisionInvalidatesCache(t *testing.T) {
	for _, tt := range []struct {
		id, guard, expression string
		rule                  analysis.Rule
	}{
		{"GrowingCollectionAggregate", "is_int", "array_sum($state)", growingcollectionaggregate.New()},
		{"GrowingCollectionJoin", "is_string", "implode(',', $state)", growingcollectionjoin.New()},
		{"GrowingCollectionDeduplication", "is_string", "count(array_unique($state))", growingcollectiondeduplication.New()},
	} {
		t.Run(tt.id, func(t *testing.T) {
			root := t.TempDir()
			caller := filepath.Join(root, "caller.php")
			helper := filepath.Join(root, "helper.php")
			writeFile(t, caller, `<?php namespace Review; function collect(array $items){$state=[];foreach($items as $item){if(`+tt.guard+`($item)){$state[]=$item;echo digest($state);}}}`)
			writeFile(t, helper, `<?php namespace Review; function digest(array $state){return `+tt.expression+`;}`)
			p, err := Open([]analysis.Rule{tt.rule}, Options{Root: root, Paths: []string{caller}, Scope: []string{root}, Cache: t.TempDir(), Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{tt.id}}})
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
						if finding.Rule == tt.id {
							count++
							if len(finding.Fixes) > 0 {
								t.Fatal("cost diagnostic offered fix")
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
			writeFile(t, helper, `<?php namespace Review; function digest(array $state){return count($state);}`)
			check(0)
			check(0)
			writeFile(t, helper, `<?php namespace Review; function digest(array $state){return `+tt.expression+`;}`)
			check(1)
		})
	}
}
