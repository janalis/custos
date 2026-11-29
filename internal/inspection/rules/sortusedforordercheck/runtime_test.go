package sortusedforordercheck

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestPHPOrderChecks(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setups := []string{
		`$input=array();`, `$input=array(1);`, `$input=array(1,2,3);`, `$input=array(3,2,1);`, `$input=array(1,1,1);`, `$input=array(1,2,2,3);`, `$input=array(3,2,2,1);`, `$input=array(1,3,2);`, `$input=array(PHP_INT_MIN,0,PHP_INT_MAX);`, `$input=array(PHP_INT_MAX,0,PHP_INT_MIN);`,
		`$input=array(2=>1,5=>2);`, `$input=array('first'=>1,'second'=>2);`, `$input=array(-1=>1,0=>2);`, `$input=array(1,2,3);unset($input[2]);`, `$input=array(1,2,3);unset($input[1]);`,
		`$input=array(1,2,3);next($input);`, `$input=array(1,2,3);end($input);next($input);`,
		`$input=array('1','2');`, `$input=array('1',1);`, `$input=array(3,2,'1');`, `$input=array(null,true,false);`, `$input=array(1.5,1.0,NAN,INF);`, `$input=array(array(1),array(2));`,
		`$input=array(new OrderObserved(1),new OrderObserved(2));`, `$input=array(3,2,new OrderObserved(1));`, `$input=array(new OrderObserved(1));`,
		`$external=2;$input=array(&$external,1,3);`, `$external=2;$input=array(1,&$external,3);`, `$external=2;$input=array(&$external,1,&$external);`,
		`$handle=\fopen('php://memory','r+');$input=array(1,$handle);`,
		`$input=array("1a",1,1,"10",1,0,2,10,1,10,0,"0a","10","1a",0,"10",0,"0a","20a",0,"0a",0,2,10,0,"1a","10","20a","20a",0,"2","10");`,
	}
	for _, descending := range []bool{false, true} {
		for _, swapped := range []bool{false, true} {
			for _, context := range []int{0, 1, 2} {
				src := sample
				builtin := "sort"
				if descending {
					builtin = "rsort"
					src = strings.Replace(src, "sort($copy)", "rsort($copy)", 1)
				}
				if swapped {
					src = strings.Replace(src, "$copy === $items", "$items === $copy", 1)
				}
				if context != 0 {
					prefix := `namespace OrderProof; function is_int($value){return true;} class ReflectionReference {static function fromArrayElement($array,$key){throw new \RuntimeException('shadowed');}}`
					if context == 2 {
						prefix += ` use function \` + builtin + ` as arrange;`
						src = strings.Replace(src, builtin+"($copy)", "arrange($copy)", 1)
					}
					src = strings.Replace(src, "<?php", "<?php "+prefix, 1)
				}
				got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("order.php", []byte(src), syntax.Options{}))
				if len(got) != 1 || len(got[0].Fixes) != 1 {
					t.Fatal(got)
				}
				ed := got[0].Fixes[0].Edits()[0]
				out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
				invocation := `class OrderObserved {public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}} $warnings=array();\set_error_handler(function($severity,$message)use(&$warnings){$warnings[]=$message;return true;});`
				for _, setup := range setups {
					invocation += setup + ` try{$result=ordered(items:$input);}catch(\Throwable $error){$result=\get_class($error).':'.$error->getMessage();}$pointer=array(\current($input),\key($input));$input[]=99;echo \serialize(array($result,$input,isset($external)?$external:null,$warnings,$pointer));$warnings=array();`
				}
				before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation).CombinedOutput()
				if err != nil {
					t.Fatal(err, string(before))
				}
				after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation).CombinedOutput()
				if err != nil {
					t.Fatal(err, string(after))
				}
				if string(before) != string(after) {
					t.Errorf("order behavior differs: descending=%v swapped=%v context=%d:\n%s\n!=\n%s", descending, swapped, context, before, after)
				}
			}
		}
	}
}
