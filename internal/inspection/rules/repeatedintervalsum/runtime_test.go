package repeatedintervalsum

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestPHPIntervalSums(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setups := []string{
		`$values=array(1,2);$queries=array(array(0,3),array(2,2));`,
		`$values=array(0,0,0);$queries=array(array(0,0),array(-1,-1),array(1,\PHP_INT_MAX));`,
		`$values=array(1,2,2,3);$queries=array(array(\PHP_INT_MIN,\PHP_INT_MAX),array(2,2),array(2,3),array(3,1));`,
		`$values=array('a'=>3,8=>1,'b'=>2);$queries=array('a'=>array(1=>3,0=>1),5=>array(4,7),'b'=>array(3,3));`,
		`$values=array(\PHP_INT_MAX,0);$queries=array(array(\PHP_INT_MAX,\PHP_INT_MAX),array(\PHP_INT_MIN,\PHP_INT_MAX),array(\PHP_INT_MIN,-1),array(\PHP_INT_MAX,\PHP_INT_MIN));`,
		`$values=array(\PHP_INT_MAX-1,1);$queries=array(array(\PHP_INT_MAX,\PHP_INT_MAX),array(0,\PHP_INT_MAX-1),array(\PHP_INT_MAX-1,\PHP_INT_MAX));`,
		`$values=array(\PHP_INT_MAX,1);$queries=array(array(0,\PHP_INT_MAX),array(1,1));`, `$values=array(\PHP_INT_MAX,\PHP_INT_MAX);$queries=array(array(0,\PHP_INT_MAX),array(\PHP_INT_MAX,\PHP_INT_MAX));`,
		`$values=array(\PHP_INT_MIN,-1,2);$queries=array(array(\PHP_INT_MIN,\PHP_INT_MAX),array(-2,2),array(2,1));`,
		`$values=array('1',2);$queries=array(array(0,3),array(1,1));`, `$values=array(1.5,2.5);$queries=array(array(0,4),array(2,3));`, `$values=array(null,true);$queries=array(array(0,3),array(0,0));`, `$values=array('2x',3);$queries=array(array(0,3),array(2,2));`,
		`$values=array(1,2);$queries=array(array(),array(0));`, `$values=array(1,2);$queries=array(array(0,3,99),array(2,2));`, `$values=array(1,2);$queries=array(array(0.0,3.0),array('0','3'));`,
		`$values=array(1,2);$queries=array(new IntervalBounds(0,3),new IntervalBounds(2,2));`, `$values=array(new IntervalObserved(1),2);$queries=array(array(0,3),array(1,2));`,
		`$external=1;$values=array(&$external,2);$queries=array(array(0,3),array(1,1));`, `$external=0;$values=array(1,2);$queries=array(array(&$external,3),array(2,2));`, `$query=array(0,3);$values=array(1,2);$queries=array(&$query,&$query);`,
		`$values=array();$queries=array(array(),new IntervalBounds(0,3));`, `$values=array(1);$queries=array(array(0,3));`, `$values=array(1,2,3);$queries=array(array(0,3));`, `$values=array(new IntervalObserved(1),2);$queries=array();`,
		`$values=array(1,2);$queries=array(array(0,3),array(1,2));next($values);end($queries);next($queries);next($queries[0]);`,
	}
	for _, context := range []int{0, 1} {
		src := sample
		if context != 0 {
			prefix := `namespace IntervalProof;const PHP_INT_MAX=3;function count($value){throw new \RuntimeException('shadowed');}function array_values($value){throw new \RuntimeException('shadowed');}function sort(&$value,$flags){throw new \RuntimeException('shadowed');}function intdiv($a,$b){throw new \RuntimeException('shadowed');}function is_int($value){return true;}function is_array($value){return true;}function array_key_exists($key,$array){return true;}class ReflectionReference {static function fromArrayElement($array,$key){throw new \RuntimeException('shadowed');}}`
			src = strings.Replace(src, "<?php", "<?php "+prefix, 1)
		}
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("interval.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		ed := got[0].Fixes[0].Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		invocation := `class IntervalObserved {public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}
 class IntervalBounds implements \ArrayAccess {public $low;public $high;function __construct($low,$high){$this->low=$low;$this->high=$high;}function offsetExists(mixed $offset):bool{return $offset===0 || $offset===1;}function offsetGet(mixed $offset):mixed{echo 'read'.$offset;return $offset===0?$this->low:$this->high;}function offsetSet(mixed $offset,mixed $value):void{}function offsetUnset(mixed $offset):void{}function __destruct(){echo 'dropBounds';}}
 $warnings=array();\set_error_handler(function($severity,$message)use(&$warnings){$warnings[]=$message;return true;});`
		for _, setup := range setups {
			invocation += setup + ` try{$result=intervalSums(queries:$queries,values:$values);$pointer=array(\current($result),\key($result));$result[]=99;}catch(\Throwable $error){$result=\get_class($error).':'.$error->getMessage();$pointer=null;}$innerPointers=array();foreach($queries as $inspect){$innerPointers[]=\is_array($inspect)?array(\current($inspect),\key($inspect)):null;}$state=array(\current($values),\key($values),\current($queries),\key($queries),$innerPointers);$values[]=99;$queries[]=array(0,99);echo \serialize(array($result,$values,$queries,isset($external)?$external:null,$warnings,$pointer,$state));$warnings=array();`
		}

		invocation += `\mt_srand(2197);for($case=0;$case<64;$case++){$values=array();$n=2+$case%11;for($i=0;$i<$n;$i++){$values[]=\mt_rand(0,20);}$queries=array();for($i=0;$i<$n+$case%4;$i++){$queries[]=array(\mt_rand(-5,25),\mt_rand(-5,25));}echo \serialize(array($values,$queries,intervalSums($values,$queries)));}`
		invocation += `echo \serialize(intervalSums(array(new IntervalObserved('T1'),new IntervalObserved('T2')),array()));try{echo \serialize(intervalSums(array(new IntervalObserved('T3'),2),array(array(0,3),array(1,2))));}catch(\Throwable $error){echo \get_class($error).':'.$error->getMessage();}`
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(after))
		}
		if string(before) != string(after) {
			t.Errorf("interval behavior differs context=%d:\n%s\n!=\n%s", context, before, after)
		}
	}
}
