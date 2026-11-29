package repeatedsetcontainmentscan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestPHPContainment(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setups := []string{
		`$needles=array();$haystack=array();`, `$needles=array('','',0,'0');$haystack=array('',0,'0');`, `$needles=array(1,'1',1);$haystack=$needles;`, `$needles=array();$haystack=array(new ContainmentObserved(1));`, `$needles=array(1);$haystack=array();`,
		`$needles=array(1,1,1);$haystack=array(1);`, `$needles=array('a','a','a');$haystack=array('a');`, `$needles=array(1,2);$haystack=array(2,1,1);`, `$needles=array(1,3);$haystack=array(1,2);`,
		`$needles=array(1);$haystack=array('1');`, `$needles=array('1');$haystack=array(1);`, `$needles=array(1,'1');$haystack=array('1',1);`, `$needles=array(1,'1');$haystack=array('1');`,
		`$needles=array(PHP_INT_MIN,PHP_INT_MAX,0);$haystack=array(PHP_INT_MAX,0,PHP_INT_MIN);`, `$needles=array((string)PHP_INT_MIN);$haystack=array(PHP_INT_MIN);`,
		`$needles=array("a\0b","\xFF",'é','日本語');$haystack=array('日本語','é',"\xFF","a\0b");`, `$needles=array('i:1','s:1','0',0);$haystack=array(0,'0','s:1','i:1');`,
		`$needles=array(null,true,false,0.0);$haystack=array(false,0.0,null,true);`, `$needles=array(NAN);$haystack=array(NAN);`, `$needles=array(array(1));$haystack=array(array(1));`,
		`$object=new ContainmentObserved(1);$needles=array($object,$object);$haystack=array($object);`, `$needles=array(new ContainmentObserved(1));$haystack=array(new ContainmentObserved(1));`,
		`$needles=array(9,new ContainmentObserved(1));$haystack=array(1);`, `$needles=array(1,new ContainmentObserved(1));$haystack=array(1);`, `$needles=array(1);$haystack=array(1,new ContainmentObserved(1));`,
		`$external='a';$needles=array(&$external,'a');$haystack=array('a');`, `$external='a';$needles=array('a');$haystack=array(1,&$external);`, `$external=2;$needles=array();$haystack=array(&$external);`,
		`$needles=array('first'=>2,5=>1);$haystack=array('a'=>1,'b'=>2);`, `$needles=array(2,1);$haystack=array(1,2);next($needles);end($haystack);`, `$needles=array(2,1);$haystack=array(1,2);end($needles);next($needles);end($haystack);next($haystack);`,
		`$handle=\fopen('php://memory','r+');$needles=array($handle);$haystack=array($handle);`,
	}
	for _, prefix := range []string{"", `namespace ContainmentProof; function is_int($value){return true;} function is_string($value){return true;} class ReflectionReference {static function fromArrayElement($array,$key){throw new \RuntimeException('shadowed');}}`, `namespace ContainmentProof; use function \in_array as present; function is_int($value){return true;} function is_string($value){return true;}`} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if strings.Contains(prefix, "present") {
			src = strings.Replace(src, "in_array($needle, $haystack, true)", "present($needle, $haystack, true)", 1)
		}
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("containment.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		ed := got[0].Fixes[0].Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		invocation := `class ContainmentObserved {public $id;function __construct($id){$this->id=$id;}function __toString(){echo 'unexpected cast';return (string)$this->id;}function __destruct(){echo 'drop'.$this->id;}} $warnings=array();\set_error_handler(function($severity,$message)use(&$warnings){$warnings[]=$message;return true;});`
		for _, setup := range setups {
			invocation += setup + ` try{$result=containsAll(haystack:$haystack,needles:$needles);}catch(\Throwable $error){$result=\get_class($error).':'.$error->getMessage();}$pointers=array(\current($needles),\key($needles),\current($haystack),\key($haystack));$needles[]=99;$haystack[]=99;echo \serialize(array($result,$needles,$haystack,isset($external)?$external:null,$warnings,$pointers));$warnings=array();`
		}

		invocation += `echo \serialize(containsAll(array(new ContainmentObserved('T1'),new ContainmentObserved('T2')),array()));
 echo \serialize(containsAll(array(1),array(1,new ContainmentObserved('T3'),new ContainmentObserved('T4'))));
 echo \serialize(containsAll(array(),array(new ContainmentObserved('T5'),new ContainmentObserved('T6'))));
 echo \serialize(containsAll(array(9,new ContainmentObserved('T7'),new ContainmentObserved('T8')),array(1)));`
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(after))
		}
		if string(before) != string(after) {
			t.Errorf("containment behavior differs in %q:\n%s\n!=\n%s", prefix, before, after)
		}
	}
}
