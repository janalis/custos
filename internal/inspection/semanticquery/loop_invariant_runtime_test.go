package semanticquery

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestLoopInvariantPHP(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, family := range []string{"string", "aggregate", "keys"} {
		operand, call, init := "$text", "strrev($text)", ""
		if family == "aggregate" {
			operand = "$data"
			call = "array_sum($data)"
			init = "$data = [1,2,3];"
		}
		if family == "keys" {
			operand = "$data"
			call = "array_keys($data)"
			init = "$data = ['a'=>1, 8=>2];"
		}
		for _, body := range []string{
			`$out[] = CALL;`,
			`if($item % 2){$out[] = CALL;}else{continue;}`,
			`$out[] = CALL;if($item===3){break;}`,
			`if($item===3){return $out;}$out[] = CALL;`,
			`try{$out[] = CALL;}finally{$trace[]=$item;}`,
			`foreach([1,2] as $inner){$out[] = CALL;}`,
		} {
			src := `<?php function runInvariant(array $items,string $text){INIT$out=[];$trace=[];foreach($items as $item){BODY}return [$out,$trace,OPERAND];}`
			src = strings.NewReplacer("INIT", init, "BODY", strings.ReplaceAll(body, "CALL", call), "OPERAND", operand).Replace(src)
			e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{family}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
			fixed := fixing.FixSource(e, "test.php", []byte(src), fixing.Options{AllowRisky: true})
			if fixed.Applied == 0 {
				t.Fatalf("no fix: %s", src)
			}
			invoke := `foreach([[],[0],[1,2,3,4]] as $items){$text="a\x00\xffb";echo serialize(runInvariant($items,$text));echo serialize([$items,$text]);}`
			before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invoke).CombinedOutput()
			if err != nil {
				t.Fatalf("%v %s", err, before)
			}
			after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(fixed.Source), "<?php")+invoke).CombinedOutput()
			if err != nil || string(before) != string(after) {
				t.Fatalf("%s\n%v\nbefore %s\nafter %s", fixed.Source, err, before, after)
			}
		}
	}
}

func TestInvariantExistingKeysPHP(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := `<?php function runInvariant(array $incoming){$data=['a'=>'','b'=>''];$trace=[];for($i=0;$i<count($data);$i++){$key=array_keys($data)[$i];if($data[$key]!==''){continue;}elseif(!empty($incoming)){$data[$key]=array_shift($incoming);}$trace[]=$key;}return [$data,$incoming,$trace];}`
	e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{"keys"}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
	out := fixing.FixSource(e, "test.php", []byte(src), fixing.Options{AllowRisky: true})
	if out.Applied != 3 {
		t.Fatalf("%+v", out)
	}
	suffix := `foreach([[],[1],[1,2,3]] as $input){echo serialize(runInvariant($input));}`
	before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+suffix).CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, before)
	}
	after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(out.Source), "<?php")+suffix).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("%v before%s after%s", err, before, after)
	}
}
