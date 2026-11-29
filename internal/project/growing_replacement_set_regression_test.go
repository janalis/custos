package project

import (
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/growingcollectionsetoperation"
	"github.com/janalis/custos/internal/inspection/rules/growingstringreplacement"
	"github.com/janalis/custos/internal/inspection/rules/loopinvariantstringdigest"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestGrowingReplacementSetHelperRevisionInvalidatesCache(t *testing.T) {
	for _, tt := range []struct {
		id, source, before, after string
		rule                      analysis.Rule
	}{
		{"GrowingStringReplacement", `function collect(array $items){$state='';foreach($items as$item){$state.='x';echo digest($state);}}`, `function digest(string $state){return str_replace('x','y',$state);}`, `function digest(string $state){return strlen($state);}`, growingstringreplacement.New()},
		{"GrowingCollectionSetOperation", `function collect(array $items){$state=[];$fixed=['skip'];foreach($items as$item){$state[]=1;echo count(digest($state,$fixed));}}`, `function digest(array $state,array $fixed){return array_diff($state,$fixed);}`, `function digest(array $state,array $fixed){return $state;}`, growingcollectionsetoperation.New()},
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

func TestGrowingReplacementSetInvariantSearchCallerRevisionInvalidatesCache(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "caller.php")
	const source = `<?php function splitRows(string $text,array $items){foreach($items as$item){echo md5($text);}}`
	writeFile(t, path, source)
	p, err := Open([]analysis.Rule{loopinvariantstringdigest.New()}, Options{Root: root, Paths: []string{path}, Cache: t.TempDir(), Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"LoopInvariantStringDigest"}}})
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
				if f.Rule == "LoopInvariantStringDigest" {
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
	writeFile(t, path, `<?php function splitRows(string $text,array $items){foreach($items as$item){$text.='x';echo md5($text);}}`)
	check(0)
	check(0)
	writeFile(t, path, source)
	check(1)
}
