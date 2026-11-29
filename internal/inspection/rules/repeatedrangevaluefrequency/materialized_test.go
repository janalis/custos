package repeatedrangevaluefrequency

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func materializedSource(first bool) string {
	src := strings.Replace(original, "foreach(array_slice($values,$query[0],$query[1]) as $value)", "foreach($slice as $value)", 1)
	if first {
		return strings.Replace(src, "$count=0;", "$slice=array_slice($values,$query[0],$query[1]);$count=0;", 1)
	}
	return strings.Replace(src, "$count=0;", "$count=0;$slice=array_slice($values,$query[0],$query[1]);", 1)
}

func TestMaterializedSlices(t *testing.T) {
	for _, first := range []bool{false, true} {
		src := materializedSource(first)
		fixed := rewritten(t, src)
		if f := syntax.ParseBest("fixed.php", []byte(fixed), syntax.Options{}); len(f.Errors) > 0 || len(engine(t).Analyze(f)) > 0 {
			t.Fatal(f.Errors)
		}
		if bin, err := exec.LookPath("php"); err == nil {
			tail := `echo serialize(rangeCounts([1,'1',2,1],[[0,4,1],[1,3,'1'],[4,0,1],[0,999,2]]));`
			before := php(t, bin, strings.TrimPrefix(src, "<?php ")+tail)
			after := php(t, bin, strings.TrimPrefix(fixed, "<?php ")+tail)
			if string(before) != string(after) {
				t.Fatal(string(before), string(after))
			}
		}
	}
}

func TestMaterializedRejectsEffectsAndAliases(t *testing.T) {
	s := materializedSource(true)
	for _, c := range [][2]string{
		{`$slice=array_slice($values,$query[0],$query[1]);`, `echo 1;`}, {"$slice=array_slice", "echo 1;array_slice"}, {"$slice=array_slice", "$query=array_slice"}, {"$count=0;", "$slice=0;"}, {"foreach($slice as $value)", "foreach($other as $value)"}, {"as $value)", "as $slice)"}, {"$slice=array_slice($values,$query[0],$query[1]);", "$slice=array_slice($values,$query[0],$query[1]);echo $slice;"},
	} {
		src := strings.Replace(s, c[0], c[1], 1)
		if got := engine(t).Analyze(syntax.ParseBest("bad.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src, got)
		}
	}
	s = materializedSource(false)
	s = strings.Replace(s, "$slice=array_slice($values,$query[0],$query[1]);", "echo 1;", 1)
	if got := engine(t).Analyze(syntax.ParseBest("bad.php", []byte(s), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}
