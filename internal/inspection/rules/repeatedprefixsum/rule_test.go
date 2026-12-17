package repeatedprefixsum

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/testing/phpcache"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function totals(array $values) { $result=[]; for($i=1;$i<=count($values);$i++){ $result[]=array_sum(array_slice($values,0,$i)); } return $result; }`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedPrefixSum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestOptimization(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	findings := e.Analyze(syntax.Parse("prefix.php", []byte(original), syntax.Options{}))
	if len(findings) != 1 || len(findings[0].Fixes) != 1 || !findings[0].Fixes[0].Risky {
		t.Fatal(findings)
	}
	edit := findings[0].Fixes[0].Edits()[0]
	fixed := original[:edit.Span.Start] + edit.NewText + original[edit.Span.End:]
	f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
	if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
		t.Fatal(fixed, f.Errors)
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, input := range []string{`array()`, `array(1)`, `array(0,0,3)`, `array(1,2,3)`, `array('x'=>1,7=>2,'q'=>4)`, `array(-1,2,3)`, `array(1.25,2.5)`, `array(1,'2',3)`, `array(1,true,null)`, `array(PHP_INT_MAX,0)`, `array(PHP_INT_MAX-1,1,0)`, `array(&$cell,2,0)`, `array(PHP_INT_MAX,1)`, `array(PHP_INT_MAX,-1,2)`, `array('x',array(1))`, `array(1,NAN,2)`, `array(1,INF)`, `array(1,new D,2)`, `array(new D)`} {
		code := `;class D{function __destruct(){echo 'd';}}error_reporting(0);$cell=1;echo serialize(totals(` + input + `)), 'e';`
		before, err := phpcache.Run(php, "-r", strings.TrimPrefix(original, "<?php ")+code)
		if err != nil {
			t.Fatalf("original %s: %v %s", input, err, before)
		}
		after, err := phpcache.Run(php, "-r", strings.TrimPrefix(fixed, "<?php ")+code)
		if err != nil || string(before) != string(after) {
			t.Fatalf("%s: before %s after %s err %v", input, before, after, err)
		}
	}
}

func BenchmarkPrefixSum(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	f := syntax.Parse("prefix.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
