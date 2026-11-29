package repeatedwindowdistinctcount

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestPHPDistinctWindows(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setups := []string{
		`$input=array();`, `$input=array(1);`, `$input=array(1,1,1,1);`, `$input=array(1,2,3,4);`, `$input=array(1,2,1,2,3);`, `$input=array(1,1,2,2,1,3,1);`, `$input=array(0,0,1,0,2,0);`,
		`$input=array(PHP_INT_MIN,PHP_INT_MAX,PHP_INT_MIN,0);`, `$input=array('a'=>1,3=>2,'b'=>1,9=>3);`, `$input=array(1,2,3,4);unset($input[1]);`, `$input=array(1,2,3);unset($input[2]);`,
		`$input=array(1,2,1,3);next($input);`, `$input=array(1,2,1,3);end($input);next($input);`,
		`$input=array(1,'1',1.0,true,2,'2');`, `$input=array(false,null,'',0,'0');`, `$input=array(NAN,NAN,INF,-0.0,0.0);`, `$input=array(array(1),array(2),array(1));`,
		`$input=array(new WindowObserved('a'),new WindowObserved('b'),new WindowObserved('a'));`, `$input=array(1,new WindowFailure(),2);`,
		`$external=2;$input=array(1,&$external,1,3);`, `$external=1;$input=array(&$external,2,&$external,3);`, `$external=1;$input=array(&$external,new WindowMutator($external),2);`,
		`$handle=\fopen('php://memory','r+');$input=array(1,$handle,2);`,
	}
	for _, context := range []int{0, 1, 2} {
		src := sample
		if context != 0 {
			prefix := `namespace WindowProof; function is_int($value){return true;} function array_values($value){throw new \RuntimeException('shadowed');} class ReflectionReference {static function fromArrayElement($array,$key){throw new \RuntimeException('shadowed');}}`
			if context == 2 {
				prefix += ` use function \count as size;use function \array_unique as dedup;use function \array_slice as windowCopy;`
				src = strings.ReplaceAll(src, "count(", "size(")
				src = strings.ReplaceAll(src, "array_unique(", "dedup(")
				src = strings.ReplaceAll(src, "array_slice(", "windowCopy(")
			}
			src = strings.Replace(src, "<?php", "<?php "+prefix, 1)
		}
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("windows.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		ed := got[0].Fixes[0].Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		invocation := `class WindowObserved {public $id;function __construct($id){$this->id=$id;}function __toString(){echo 'cast'.$this->id;return $this->id;}function __destruct(){echo 'drop'.$this->id;}}
 class WindowFailure {function __toString(){throw new \RuntimeException('conversion');}function __destruct(){echo 'dropFail';}}
 class WindowMutator {public $cell;function __construct(&$cell){$this->cell=&$cell;}function __toString(){$this->cell=7;return '7';}}
 $warnings=array();\set_error_handler(function($severity,$message)use(&$warnings){$warnings[]=$message;return true;});`
		for _, setup := range setups {
			invocation += `foreach(array(-2,-1,0,1,2,3,4,5,6,7,PHP_INT_MAX) as $width){` + setup + ` try{$result=distinctWindows(width:$width,items:$input);$pointer=array(\current($result),\key($result));$result[]=99;}catch(\Throwable $error){$result=\get_class($error).':'.$error->getMessage();$pointer=null;}$state=array(\current($input),\key($input));$input[]=99;echo \serialize(array($width,$result,$input,isset($external)?$external:null,$warnings,$pointer,$state));$warnings=array();}`
		}
		invocation += `echo \serialize(distinctWindows(array(new WindowObserved('T1'),new WindowObserved('T2')),3)); echo \serialize(distinctWindows(array(new WindowObserved('T3'),new WindowObserved('T4')),1));`
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(after))
		}
		if string(before) != string(after) {
			t.Errorf("window behavior differs context=%d:\n%s\n!=\n%s", context, before, after)
		}
	}
}
