package project

import (
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/growingcollectionfilter"
	"github.com/janalis/custos/internal/inspection/rules/growingstringsplit"
	"github.com/janalis/custos/internal/inspection/rules/loopinvariantstringsearch"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestGrowingSplitFilterHelperRevisionInvalidatesCache(t *testing.T) {
	for _, tt := range []struct {
		id, source, before, after string
		rule                      analysis.Rule
	}{
		{"GrowingStringSplit", `function collect(array $items){$state='';foreach($items as$item){$state.='x';echo count(digest($state));}}`, `function digest(string $state){return explode(',',$state);}`, `function digest(string $state){return [$state];}`, growingstringsplit.New()},
		{"GrowingCollectionFilter", `function collect(array $items){$state=[];foreach($items as$item){$state[]='x';echo count(digest($state));}}`, `function digest(array $state){return array_filter($state);}`, `function digest(array $state){return $state;}`, growingcollectionfilter.New()},
	} {
		t.Run(tt.id, func(t *testing.T) {
			root := t.TempDir()
			caller := filepath.Join(root, "caller.php")
			helper := filepath.Join(root, "helper.php")
			writeFile(t, caller, `<?php namespace Review; `+tt.source)
			writeFile(t, helper, `<?php namespace Review; `+tt.before)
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
			writeFile(t, helper, `<?php namespace Review; `+tt.after)
			check(0)
			check(0)
			writeFile(t, helper, `<?php namespace Review; `+tt.before)
			check(1)
		})
	}
}

func TestGrowingSplitFilterInvariantSearchCallerRevisionInvalidatesCache(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "caller.php")
	const source = `<?php function splitRows(string $text,array $items){foreach($items as$item){echo strpos($text,'wanted');}}`
	writeFile(t, path, source)
	p, err := Open([]analysis.Rule{loopinvariantstringsearch.New()}, Options{Root: root, Paths: []string{path}, Cache: t.TempDir(), Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"LoopInvariantStringSearch"}}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(want int) {
		t.Helper()
		got := 0
		for _, r := range p.AnalyzeReport() {
			if r.Err != nil {
				t.Fatal(r.Err)
			}
			for _, f := range r.Findings {
				if f.Rule == "LoopInvariantStringSearch" {
					got++
					if len(f.Fixes) != 0 {
						t.Fatal("split diagnostic offered fix")
					}
				}
			}
		}
		if got != want {
			t.Fatalf("want%d got%d", want, got)
		}
	}
	check(1)
	check(1)
	writeFile(t, path, `<?php function splitRows(string $text,array $items){foreach($items as$item){$text.='x';echo strpos($text,'wanted');}}`)
	check(0)
	check(0)
	writeFile(t, path, source)
	check(1)
}
