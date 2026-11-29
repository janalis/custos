package project

import (
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/growingcollectionsearch"
	"github.com/janalis/custos/internal/inspection/rules/growingstringtransform"
	"github.com/janalis/custos/internal/inspection/rules/loopinvariantstringsplit"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestGrowingSearchTransformHelperRevisionInvalidatesCache(t *testing.T) {
	for _, tt := range []struct {
		id, source, before, after string
		rule                      analysis.Rule
	}{
		{"GrowingCollectionSearch", `function collect(array $items){$state=[];foreach($items as$item){$state[]='x';echo digest($state);}}`, `function digest(array $state){return in_array('wanted',$state,true);}`, `function digest(array $state){return count($state);}`, growingcollectionsearch.New()},
		{"GrowingStringTransform", `function collect(array $items){$state='';foreach($items as$item){$state.='x';echo digest($state);}}`, `function digest(string $state){return strrev($state);}`, `function digest(string $state){return strlen($state);}`, growingstringtransform.New()},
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

func TestGrowingSearchTransformSplitCallerRevisionInvalidatesCache(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "caller.php")
	const source = `<?php function splitRows(string $text,array $items){foreach($items as$item){echo count(explode(',',$text));}}`
	writeFile(t, path, source)
	p, err := Open([]analysis.Rule{loopinvariantstringsplit.New()}, Options{Root: root, Paths: []string{path}, Cache: t.TempDir(), Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"LoopInvariantStringSplit"}}})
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
				if f.Rule == "LoopInvariantStringSplit" {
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
	writeFile(t, path, `<?php function splitRows(string $text,array $items){foreach($items as$item){$text.='x';echo count(explode(',',$text));}}`)
	check(0)
	check(0)
	writeFile(t, path, source)
	check(1)
}
