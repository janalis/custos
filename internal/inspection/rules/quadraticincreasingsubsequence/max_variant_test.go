package quadraticincreasingsubsequence

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func maxSample() string {
	return strings.NewReplacer("$values[$j] < $values[$i] && $lengths[$j] + 1 > $lengths[$i]", "$values[$j] < $values[$i]", "$lengths[$i] = $lengths[$j] + 1;", "$lengths[$i] = max($lengths[$i], $lengths[$j] + 1);", "if ($lengths[$i] > $best) {\n            $best = $lengths[$i];\n        }", "$best = max($best, $lengths[$i]);").Replace(sample)
}

func TestMaxVariant(t *testing.T) {
	source := maxSample()
	e := engine(t, phpversion.PHP80)
	if got := e.Analyze(syntax.ParseBest("max.php", []byte(source), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
	changes := [][2]string{{"$lengths[$i] = max($lengths[$i], $lengths[$j] + 1);", "echo 1;"}, {"max($lengths[$i], $lengths[$j] + 1)", "max($lengths[$j] + 1, $lengths[$i])"}, {"$best = max($best, $lengths[$i]);", "echo 1;"}, {"max($best, $lengths[$i])", "max($lengths[$i], $best)"}, {"max($best, $lengths[$i])", "max(...$lengths)"}, {"$values[$j] < $values[$i]", "$values[$j] <= $values[$i]"}}
	for _, change := range changes {
		src := strings.Replace(source, change[0], change[1], 1)
		if got := e.Analyze(syntax.ParseBest("max.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestMaxVariantPHP(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := maxSample()
	fixed := fixing.FixSource(engine(t, phpversion.PHP80), "max.php", []byte(src), fixing.Options{AllowRisky: true})
	if fixed.Applied != 1 {
		t.Fatal("no max fix")
	}
	invoke := `$cell=2;$cases=[[],[1],[2,2,2],[3,1,2,4],[PHP_INT_MIN,PHP_INT_MAX],[&$cell,1,3]];mt_srand(8193);for($case=0;$case<600;$case++){$values=[];for($i=0;$i<$case%35;$i++){$values[]=mt_rand(-12,12);}$cases[]=$values;}foreach($cases as $values){echo serialize(increasingLength($values));}`
	before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invoke).CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, before)
	}
	after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(fixed.Source), "<?php")+invoke).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("%v %s -> %s", err, before, after)
	}
}

func BenchmarkLISMax(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	file := syntax.ParseBest("max.php", []byte(maxSample()), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}
