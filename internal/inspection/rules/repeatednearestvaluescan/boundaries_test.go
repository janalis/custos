package repeatednearestvaluescan

import (
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function nearest", "function &nearest"},
		{"array $values", "$values"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"$out=[];", "echo 1;"},
		{"$out=[];", "$out=&$values;"},
		{"$out=[];", "$out+=[];"},
		{"$out=[];", "$out=0;"},
		{"$out=[];", "$out=[1];"},
		{"$out=[];", "$out=[];echo 1;"},
		{"foreach($queries as $query)", "while(true)"},
		{"foreach($queries as $query)", "foreach($queries as &$query)"},
		{"foreach($queries as $query)", "foreach($queries as $key=>$query)"},
		{"foreach($queries as $query)", "foreach($values as $query)"},
		{"$best=null;", "echo 1;"},
		{"$best=null;", "$best=0;"},
		{"$best=null;", "$best[0]=null;"},
		{"$distance=PHP_INT_MAX;", "echo 1;"},
		{"$distance=PHP_INT_MAX;", "$distance=0;"},
		{"$best=null;", "$best=null;echo 1;"},
		{"foreach($values as $value)", "while(true)"},
		{"foreach($values as $value)", "foreach($values as &$value)"},
		{"foreach($values as $value)", "foreach($values as $key=>$value)"},
		{"foreach($values as $value)", "foreach($other as $value)"},
		{"$candidate=abs($value-$query);", "echo 1;"},
		{"$candidate=abs($value-$query);", "$candidate=0;"},
		{"abs($value-$query)", "custom($value-$query)"},
		{"abs($value-$query)", "abs()"},
		{"abs($value-$query)", "abs(num:$value-$query)"},
		{"abs($value-$query)", "abs(...[$value-$query])"},
		{"abs($value-$query)", "abs(1)"},
		{"abs($value-$query)", "abs($value+$query)"},

		{"$candidate=abs($value-$query);", "$candidate=abs($value-$query);echo 1;"},
		{"if($candidate<$distance){$distance=$candidate;$best=$value;}", "echo 1;"},
		{"if($candidate<$distance){$distance=$candidate;$best=$value;}", "if($candidate<$distance){$distance=$candidate;$best=$value;}else{echo 1;}"},
		{"$candidate<$distance", "true"},
		{"$candidate<$distance", "$candidate<=$distance"},
		{"$candidate<$distance", "$other<$distance"},
		{"$candidate<$distance", "$candidate<$other"},
		{"$distance=$candidate;$best=$value;", "echo 1;"},
		{"$distance=$candidate;$best=$value;", "$distance=$candidate;"},
		{"$distance=$candidate;$best=$value;", "echo 1;$best=$value;"},
		{"$distance=$candidate;$best=$value;", "$distance=$candidate;echo 1;"},
		{"$distance=$candidate;$best=$value;", "$other=$candidate;$best=$value;"},
		{"$distance=$candidate;$best=$value;", "$distance=$other;$best=$value;"},
		{"$distance=$candidate;$best=$value;", "$distance=$candidate;$other=$value;"},
		{"$distance=$candidate;$best=$value;", "$distance=$candidate;$best=$other;"},
		{"$out[]=$best;", "echo 1;"},
		{"$out[]=$best;", "$out[]=$other;"},
		{"$out[]=$best;", "$out=$best;"},
		{"$out[]=$best;", "$out[0]=$best;"},
		{"$out[]=$best;", "$other[]=$best;"},
		{"return $out;", "echo $out;"},
		{"return $out;", "return $best;"},
	}
	for _, change := range changes {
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
	for _, pair := range [][2]string{{"$candidate", "$distance"}, {"$best", "$query"}, {"$distance", "$values"}, {"$out", "$_GET"}, {"$best", "$this"}, {"$value", "$query"}} {
		src := strings.ReplaceAll(original, pair[0], pair[1])
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("roles.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	for _, capture := range []string{"&$unused", "$out", "$values", "$queries", "$query", "$best", "$distance", "$value", "$candidate"} {
		src := strings.Replace(strings.Replace(original, "function nearest", "$fn=function", 1), "){", ")use("+capture+"){", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	for _, prefix := range []string{`<?php namespace Other;function abs($x){return 0;} `, `<?php namespace Other;const PHP_INT_MAX=1; `} {
		src := strings.Replace(original, "<?php ", prefix, 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("names.php", []byte(src), syntax.Options{})); len(got) != 0 {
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
	src = strings.NewReplacer("$values", "$__custosNearestRows", "$queries", "$__custosNearest1Query", "$out", "$__custosNearest2Result").Replace(original)
	fixed := rewritten(t, src)
	if !strings.Contains(fixed, "$__custosNearest3Rows") {
		t.Fatal(fixed)
	}
	src = strings.ReplaceAll(original, "$out", "$__custosNearest"+strings.Repeat("_", 1<<17)+"Result")
	start := testbudget.CPU()
	rewritten(t, src)
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatal(elapsed)
	}
}
