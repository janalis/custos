package repeatedrangeboundedcount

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
		{`$query[2]`, `2`},
		{`$query[3]`, `3`},
		{`$value>=$query[2]`, `$value>$query[2]`},
		{`$value<=$query[3]`, `$value<$query[3]`},
		{`$value<=$query[3]`, `true`},

		{"function bounded", "function &bounded"},
		{"array $values", "$values"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"$values", "$_GET"},
		{"$out=[];", "echo 1;"},
		{"$out=[];", "$out=&$values;"},
		{"$out=[];", "$out+=[];"},
		{"$out=[];", "$out[0]=[];"},
		{"$out=[];", "$out=0;"},
		{"$out=[];", "$out=[1];"},
		{"$out=[];", "$values=[];"},
		{"foreach($queries as $query)", "while(true)"},
		{"foreach($queries as $query)", "foreach($queries as &$query)"},
		{"foreach($queries as $query)", "foreach($queries as $key=>$query)"},
		{"foreach($queries as $query)", "foreach($values as $query)"},
		{"foreach($queries as $query)", "foreach($queries as $out)"},
		{"$count=0;", "echo 1;"},
		{"$count=0;", "$count=1;"},
		{"$count=0;", "$count='0';"},
		{"$count=0;", "$query=0;"},
		{"$count=0;", "$count=0;echo 1;"},
		{"foreach(array_slice($values,$query[0],$query[1])as$value)", "while(true)"},
		{"as$value", "as&$value"},
		{"as$value", "as$key=>$value"},
		{"as$value", "as$queries"},
		{"array_slice($values,$query[0],$query[1])", "$values "},
		{"array_slice($values,$query[0],$query[1])", "array_slice($values)"},
		{"array_slice($values,$query[0],$query[1])", "array_slice(array:$values,offset:$query[0],length:$query[1])"},
		{"array_slice($values,$query[0],$query[1])", "array_slice(...$values,$query[0],$query[1])"},
		{"array_slice($values,$query[0],$query[1])", "array_slice($other,$query[0],$query[1])"},
		{"$query[0]", "$query[1]"},
		{"$query[1]", "$query['1']"},
		{"if($value>=$query[2]&&$value<=$query[3]){$count++;}", "echo 1;"},
		{"if($value>=$query[2]&&$value<=$query[3]){$count++;}", "if($value>=$query[2]&&$value<=$query[3]){$count++;}else{echo 1;}"},
		{"$value>=$query[2]&&$value<=$query[3]", "true"},
		{"$value>=$query[2]&&$value<=$query[3]", "$value<=$query[2]"},
		{"$value>=$query[2]&&$value<=$query[3]", "$other<$query[2]"},
		{"$value>=$query[2]&&$value<=$query[3]", "$value<2"},
		{"$value>=$query[2]&&$value<=$query[3]", "$value<$other[2]"},
		{"$count++;", "return;"},
		{"$count++;", "echo 1;"},
		{"$count++;", "$count--;"},
		{"$count++;", "$other++;"},
		{"$count++;", "$count++;echo 1;"},
		{"$out[]=$count;", "echo 1;"},
		{"$out[]=$count;", "$out[]=$other;"},
		{"$out[]=$count;", "$out=$count;"},
		{"$out[]=$count;", "$out[0]=$count;"},
		{"$out[]=$count;", "$other[]=$count;"},
		{"return $out;", "echo $out;"},
		{"return $out;", "return $values;"},
		{"$out=[];", "$out=[];echo 1;"},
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
	for _, pair := range [][2]string{{"$queries", "$values"}, {"$query", "$count"}, {"$value", "$count"}} {
		src := strings.ReplaceAll(original, pair[0], pair[1])
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("roles.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	for _, capture := range []string{"&$unused", "$out", "$values", "$queries", "$query", "$count", "$value"} {
		src := strings.Replace(strings.Replace(original, "function bounded", "$fn=function", 1), "){", ")use("+capture+"){", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	src := strings.Replace(original, "<?php ", "<?php namespace Other;function array_slice($a,$b,$c){return[];}", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("shadow.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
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
	if fileHasTicks(f) {
		t.Fatal("strict_types")
	}
	f.Memo(ticksMemo{}, func() any { return true })
	if fileHasTicks(f) {
		t.Fatal("memo replaced")
	}
	rewritten(t, src)
	src = strings.NewReplacer("$values", "$__custosBoundedCountRows", "$queries", "$__custosBoundedCount1Query", "$out", "$__custosBoundedCount2Result").Replace(original)
	fixed := rewritten(t, src)
	if !strings.Contains(fixed, "$__custosBoundedCount3Rows") {
		t.Fatal(fixed)
	}
	src = strings.ReplaceAll(original, "$out", "$__custosBoundedCount"+strings.Repeat("_", 1<<17)+"Result")
	start := testbudget.CPU()
	rewritten(t, src)
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatal(elapsed)
	}
}
