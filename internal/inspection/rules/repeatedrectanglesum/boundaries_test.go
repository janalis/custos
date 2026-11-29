package repeatedrectanglesum

import (
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func TestRejectedShapes(t *testing.T) {
	for _, change := range [][2]string{
		{"function rectangles", "function &rectangles"},
		{"array $matrix", "$matrix"},
		{"array $matrix", "array &$matrix"},
		{"array $matrix", "array ...$matrix"},
		{"array $matrix", "array $matrix=[]"},
		{"$out=[];", "echo 1;"},
		{"$out=[];", "$out=&$matrix;"},
		{"$out=[];", "$out+=[];"},
		{"$out=[];", "$out=0;"},
		{"$out=[];", "$out[0]=[];"},
		{"$out=[];", "$out=[1];"},
		{"$out=[];", "$out=[];echo 1;"},
		{"foreach($queries as $query)", "while(true)"},
		{"foreach($queries as $query)", "foreach($queries as &$query)"},
		{"foreach($queries as $query)", "foreach($queries as $key=>$query)"},
		{"foreach($queries as $query)", "foreach($matrix as $query)"},
		{"$sum=0;", "echo 1;"},
		{"$sum=0;", "$sum=1;"},
		{"$sum=0;", "$sum='0';"},
		{"$sum=0;", "$sum=0;echo 1;"},
		{"for($row=$query[0];$row<=$query[2];$row++)", "while(true)"},
		{"$row=$query[0]", "$row=0"},
		{"$row=$query[0]", "$row=$query['0']"},
		{"$row=$query[0]", "$row=$other[0]"},
		{"$row=$query[0]", "$row=$query[0],$x=1"},
		{"$row<=$query[2]", "true"},
		{"$row<=$query[2]", "$row<$query[2]"},
		{"$row<=$query[2]", "$other<=$query[2]"},
		{"$row<=$query[2]", "$row<=2"},
		{"$row++", "$row+=1"},
		{"$row++", "$row--"},
		{"$row++", "$other++"},
		{"for($col=$query[1];$col<=$query[3];$col++){$sum+=$matrix[$row][$col];}", "echo 1;"},
		{"$col=$query[1]", "$col=0"},
		{"$sum+=$matrix[$row][$col];", "return;"},
		{"$sum+=$matrix[$row][$col];", "echo 1;"},
		{"$sum+=$matrix[$row][$col];", "$sum-=$matrix[$row][$col];"},
		{"$sum+=$matrix[$row][$col];", "$other+=$matrix[$row][$col];"},
		{"$sum+=$matrix[$row][$col];", "$sum+=0;"},
		{"$sum+=$matrix[$row][$col];", "$sum+=$matrix[$row];"},
		{"$sum+=$matrix[$row][$col];", "$sum+=$matrix[$row][$other];"},
		{"$sum+=$matrix[$row][$col];", "$sum+=$other[$row][$col];"},
		{"$sum+=$matrix[$row][$col];", "$sum+=$matrix[$col][$col];"},
		{"$sum+=$matrix[$row][$col];", "$sum+=$matrix[$row][$col];echo 1;"},
		{"$out[]=$sum;", "echo 1;"},
		{"$out[]=$sum;", "$out[]=$other;"},
		{"$out[]=$sum;", "$out=$sum;"},
		{"$out[]=$sum;", "$out[0]=$sum;"},
		{"$out[]=$sum;", "$other[]=$sum;"},
		{"return $out;", "echo $out;"},
		{"return $out;", "return $sum;"},
	} {
		src := strings.Replace(original, change[0], change[1], 1)
		if src == original {
			t.Fatal(change)
		}
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(src, f.Errors)
		}
		if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	for _, pair := range [][2]string{{"$queries", "$matrix"}, {"$row", "$col"}, {"$sum", "$out"}, {"$out", "$_GET"}, {"$sum", "$this"}} {
		src := strings.ReplaceAll(original, pair[0], pair[1])
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("roles.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	for _, capture := range []string{"&$unused", "$matrix", "$queries", "$out", "$query", "$sum", "$row", "$col"} {
		src := strings.Replace(strings.Replace(original, "function rectangles", "$fn=function", 1), "){", ")use("+capture+"){", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestFixGuardsAndNames(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "$out=[];", "/* keep */$out=[];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1), original + "echo __LINE__;"} {
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("guard.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
	src := strings.Replace(original, "<?php ", "<?php declare(strict_types=1);", 1)
	f := syntax.ParseBest("strict.php", []byte(src), syntax.Options{})
	if observableFile(f) {
		t.Fatal("strict_types")
	}
	f.Memo(fileMemo{}, func() any { return true })
	if observableFile(f) {
		t.Fatal("memo replaced")
	}
	rewritten(t, src)
	src = strings.NewReplacer("$matrix", "$__custosRectangleRows", "$queries", "$__custosRectangle1Query", "$out", "$__custosRectangle2Result").Replace(original)
	fixed := rewritten(t, src)
	if !strings.Contains(fixed, "$__custosRectangle3Rows") {
		t.Fatal(fixed)
	}
	src = strings.ReplaceAll(original, "$out", "$__custosRectangle"+strings.Repeat("_", 1<<17)+"Result")
	start := testbudget.CPU()
	rewritten(t, src)
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatal(elapsed)
	}
}
