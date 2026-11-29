package semanticquery

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestInvariantReferenceConsumers(t *testing.T) {
	for _, consumer := range []string{`reset(array_keys($data))`, `\reset(array_keys($data))`, `saveArray(array_keys($data))`, `saveArray(value:array_keys($data))`, `reset(array_keys($data)[0])`} {
		src := `<?php function saveArray(&$value){$GLOBALS['retained']=&$value;} function run(array $items){$data=[1,2];foreach($items as $item){` + consumer + `;}}`
		e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{"keys"}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
		got := e.Analyze(syntax.ParseBest("reference.php", []byte(src), syntax.Options{}))
		for _, d := range got {
			if len(d.Fixes) > 0 {
				t.Fatalf("reference consumer fixed: %s", consumer)
			}
		}
		fixed := fixing.FixSource(e, "reference.php", []byte(src), fixing.Options{AllowRisky: true})
		if fixed.Applied != 0 || string(fixed.Source) != src {
			t.Fatalf("reference consumer rewritten: %s", consumer)
		}
	}
}

func TestPHPReferenceTemporarySemantics(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, consumer := range []string{`reset(CALL)`, `saveArray(CALL)`} {
		prefix := `$data=[1,2];$cache=null;set_error_handler(function($severity,$message){echo 'notice;';return true;});function saveArray(&$value){$GLOBALS['retained']=&$value;}try{`
		suffix := `;echo 'ok';}catch(Throwable $error){echo get_class($error);}`
		original, err := exec.Command(php, "-n", "-r", prefix+strings.ReplaceAll(consumer, "CALL", `array_keys($data)`)+suffix).CombinedOutput()
		if err != nil || string(original) != "notice;ok" {
			t.Fatalf("original %s: %v %s", consumer, err, original)
		}
		cached, err := exec.Command(php, "-n", "-r", prefix+strings.ReplaceAll(consumer, "CALL", `($cache??=array_keys($data))`)+suffix).CombinedOutput()
		if err != nil || string(cached) != "Error" {
			t.Fatalf("cached %s: %v %s", consumer, err, cached)
		}
	}
}

func TestInvariantKeyMutationDuringAssignment(t *testing.T) {
	src := `<?php function keyRhs(array $items){$a=[7];$key=0;$out=[];foreach($items as $item){$out[]=array_keys($a);if(isset($a[$key])){$a[$key]=$key++;}}return $out;}`
	e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{"keys"}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
	got := e.Analyze(syntax.ParseBest("key.php", []byte(src), syntax.Options{}))
	if len(got) != 0 {
		t.Fatalf("key mutation certified: %+v", got)
	}
	fixed := fixing.FixSource(e, "key.php", []byte(src), fixing.Options{AllowRisky: true})
	if fixed.Applied != 0 || string(fixed.Source) != src {
		t.Fatal("key mutation rewritten")
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	output, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+`echo json_encode(keyRhs([1,2,3]));`).CombinedOutput()
	if err != nil || string(output) != `[[0],[0,1],[0,1,2]]` {
		t.Fatalf("%v %s", err, output)
	}
}

func TestInvariantKeyMutationAcrossCycle(t *testing.T) {
	src := `<?php function keyCycle(array $items){$a=[7];$key=0;$out=[];foreach($items as $item){$out[]=array_keys($a);if(isset($a[$key])){do{$a[$key]=1;}while(++$key<2);}}return $out;}`
	e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{"keys"}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
	got := e.Analyze(syntax.ParseBest("cycle.php", []byte(src), syntax.Options{}))
	if len(got) != 0 {
		t.Fatalf("cross-cycle certificate accepted: %+v", got)
	}
	fixed := fixing.FixSource(e, "cycle.php", []byte(src), fixing.Options{AllowRisky: true})
	if fixed.Applied != 0 || string(fixed.Source) != src {
		t.Fatal("cross-cycle key mutation rewritten")
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	output, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+`echo json_encode(keyCycle([1,2,3]));`).CombinedOutput()
	if err != nil || string(output) != `[[0],[0,1],[0,1]]` {
		t.Fatalf("%v %s", err, output)
	}
}

func TestInvariantLineConstantBarrier(t *testing.T) {
	for _, c := range []struct{ family, init, call string }{
		{"keys", `$data=[1,2];`, `array_keys($data)`},
		{"aggregate", `$data=[1,2];`, `array_sum($data)`},
		{"string", "", `strrev($text)`},
	} {
		src := "<?php\nfunction run(array $items,string $text){" + c.init + "foreach($items as $item){$out[]=" + c.call + ";}}\nfunction observe(){return __LINE__;}\necho observe();"
		e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{c.family}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
		if got := e.Analyze(syntax.ParseBest("line.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatalf("%s: line-sensitive file certified", c.family)
		}
		out := fixing.FixSource(e, "line.php", []byte(src), fixing.Options{AllowRisky: true})
		if out.Applied != 0 || string(out.Source) != src {
			t.Fatal("line-sensitive file rewritten")
		}
		// An equal-length, line-independent magic constant permits the same edit
		// ranges, demonstrating why restoring __LINE__ after caching is observable.
		mirror := strings.ReplaceAll(src, "__LINE__", "__FILE__")
		allowed := fixing.FixSource(e, "line.php", []byte(mirror), fixing.Options{AllowRisky: true})
		if allowed.Applied != 3 {
			t.Fatal("line-independent constant blocked")
		}
		php, err := exec.LookPath("php")
		if err != nil {
			t.Skip("php unavailable")
		}
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")).CombinedOutput()
		if err != nil {
			t.Fatalf("%v %s", err, before)
		}
		unsafe := strings.ReplaceAll(string(allowed.Source), "__FILE__", "__LINE__")
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(unsafe, "<?php")).CombinedOutput()
		if err != nil || string(before) == string(after) {
			t.Fatalf("line change unobserved: %v %s -> %s", err, before, after)
		}
	}
}
