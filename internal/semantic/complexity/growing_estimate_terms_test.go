package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestGrowingEstimateTerms(t *testing.T) {
	for _, c := range []struct{ body, want string }{{`$a=[];foreach($items as$v){$a[]=$v;sort($a);}`, "sort comparisons"}, {`$s='';foreach($items as$v){$s.='x';strpos($s,'needle');}`, "early matches"}, {`$a=[];foreach($items as$v){$a[]=$v;count(array_keys($a));}`, "array projection"}} {
		f := scanParse("terms.php", "<?php function f(array $items){"+c.body+"}")
		got := Analyze([]*syntax.File{f})
		if len(got) != 1 || !strings.Contains(strings.Join(got[0].Assumptions, ";"), c.want) {
			t.Fatal(c.want, got)
		}
	}
}
