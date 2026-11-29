package project

import (
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/loopinvariantcollectionfilter"
	"github.com/janalis/custos/internal/inspection/rules/loopinvariantcollectionjoin"
	"github.com/janalis/custos/internal/inspection/rules/loopinvariantstringreplacement"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestInvariantJoinFilterCallerRevisionInvalidatesCache(t *testing.T) {
	for _, tt := range []struct {
		id, before, after string
		rule              analysis.Rule
	}{
		{"LoopInvariantCollectionJoin", `function f($items){$a=['x'];foreach($items as$v){implode(',',$a);}}`, `function f($items){$a=['x'];foreach($items as$v){$a[]='y';implode(',',$a);}}`, loopinvariantcollectionjoin.New()},
		{"LoopInvariantCollectionFilter", `function f($items){$a=[1,'x'];foreach($items as$v){array_filter($a);}}`, `function f($items){$a=[1,'x'];foreach($items as$v){$a[]=1;array_filter($a);}}`, loopinvariantcollectionfilter.New()},
		{"LoopInvariantStringReplacement", `function f(string $text,$items){foreach($items as$v){str_replace('x','y',$text);}}`, `function f(string $text,$items){foreach($items as$v){$text.='x';str_replace('x','y',$text);}}`, loopinvariantstringreplacement.New()},
	} {
		t.Run(tt.id, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "caller.php")
			writeFile(t, path, "<?php "+tt.before)
			p, err := Open([]analysis.Rule{tt.rule}, Options{Root: root, Paths: []string{path}, Cache: t.TempDir(), Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{tt.id}}})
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
						if f.Rule == tt.id {
							got++
							if len(f.Fixes) != 0 {
								t.Fatal("invariant diagnostic offered fix")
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
			writeFile(t, path, "<?php "+tt.after)
			check(0)
			check(0)
			writeFile(t, path, "<?php "+tt.before)
			check(1)
		})
	}
}
