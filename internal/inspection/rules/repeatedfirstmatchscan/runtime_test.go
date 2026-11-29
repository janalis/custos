package repeatedfirstmatchscan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestPHPFirstMatches(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setups := []string{
		`$keys=array();$rows=array();`, `$keys=array();$rows=array(new FirstRowAccess(1,'empty'));`, `$keys=array(1);$rows=array();`,
		`$keys=array(1);$rows=array(array('group'=>1,'id'=>'first'),array('group'=>1,'id'=>'second'));`, `$keys=array(1,1,1);$rows=array(array('group'=>1,'id'=>'first'));`,
		`$keys=array(2,1,3);$rows=array(array('group'=>1,'id'=>'one'),array('group'=>2,'id'=>'two'));`,
		`$keys=array(1,'1');$rows=array(array('group'=>1,'id'=>'int'),array('group'=>'1','id'=>'string'));`, `$keys=array('1',1);$rows=array(array('group'=>1,'id'=>'int'),array('group'=>'1','id'=>'string'));`, `$keys=array(1,'x','1',1);$rows=array(array('group'=>1,'id'=>'int'),array('group'=>'1','id'=>'string'),array('group'=>'x','id'=>'x'));`, `$keys=array(1,'1');$rows=array(array('group'=>1,'id'=>'int'));`,
		`$keys=array('',0,'0');$rows=array(array('group'=>'','id'=>'empty'),array('group'=>0,'id'=>'int'),array('group'=>'0','id'=>'string'));`, `$keys=array(\PHP_INT_MAX,\PHP_INT_MIN);$rows=array(array('group'=>\PHP_INT_MIN,'id'=>'min'),array('group'=>\PHP_INT_MAX,'id'=>'max'));`,
		`$keys=array("a\0b","\xFF",'é');$rows=array(array('group'=>"\xFF",'id'=>'binary'),array('group'=>'é','id'=>'utf8'),array('group'=>"a\0b",'id'=>'nul'));`,
		`$keys=array(true,null,0.0);$rows=array(array('group'=>true,'id'=>'bool'),array('group'=>null,'id'=>'null'),array('group'=>0.0,'id'=>'float'));`,
		`$object=new FirstObserved('key');$keys=array($object);$rows=array(array('group'=>$object,'id'=>'object'));`, `$keys=array(array(1));$rows=array(array('group'=>array(1),'id'=>'array'));`,
		`$keys=array(1);$rows=array(array('missing'=>1),array('group'=>1,'id'=>'found'));`, `$keys=array(1);$rows=array(array('group'=>1,'id'=>'found'),array('missing'=>2));`,
		`$keys=array(1);$rows=array(array('group'=>1,'id'=>'found','extra'=>new FirstObserved('payload')));`, `$keys=array(1);$rows=array(array('group'=>1,'id'=>'first'),array('group'=>1,'id'=>'ignored','extra'=>new FirstObserved('latePayload')));`, `$keys=array(1);$rows=array(array('group'=>1,'extra'=>array(1,2)));`, `$keys=array(1);$rows=array(array('group'=>1,'id'=>'found','extra'=>null,'bool'=>true,'float'=>NAN));`,
		`$keys=array(1);$rows=array(new FirstRowAccess(1,'access'));`, `$keys=array(1);$rows=array(array('group'=>1,'id'=>'first'),new FirstRowAccess(2,'ignored'));`, `$keys=array(1);$rows=array('bad');`,
		`$external=1;$keys=array(&$external);$rows=array(array('group'=>1,'id'=>'refkey'));`, `$row=array('group'=>1,'id'=>'refrow');$keys=array(1);$rows=array(&$row);`, `$external=1;$keys=array(1);$rows=array(array('group'=>&$external,'id'=>'refgroup'));`, `$external='before';$keys=array(1);$rows=array(array('group'=>1,'id'=>&$external));`,
		`$keys=array(1,2);$rows=array(array('group'=>1,'id'=>'a'),array('group'=>2,'id'=>'b'));next($keys);end($rows);next($rows[0]);`, `$keys=array(1,2);$rows=array(array('group'=>1,'id'=>'a'),array('group'=>2,'id'=>'b'));end($keys);next($keys);end($rows);next($rows);`,
		`$handle=\fopen('php://memory','r+');$keys=array(1);$rows=array(array('group'=>1,'id'=>'resource','extra'=>$handle));`,
	}
	for _, context := range []int{0, 1, 2, 3} {
		src := sample
		group := "'group'"
		if context == 1 {
			prefix := `namespace FirstProof;function is_int($value){return true;}function is_string($value){return true;}function is_array($value){return true;}function is_scalar($value){return true;}function array_key_exists($key,$array){return true;}class ReflectionReference {static function fromArrayElement($array,$key){throw new \RuntimeException('shadowed');}}`
			src = strings.Replace(src, "<?php", "<?php "+prefix, 1)
		}
		if context == 2 {
			group = "'@PREFIX@'"
			src = strings.ReplaceAll(src, "'group'", group)
		}
		if context == 3 {
			group = "'0'"
			src = strings.ReplaceAll(src, "'group'", group)
		}
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("first.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		ed := got[0].Fixes[0].Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		invocation := `class FirstObserved {public $id;function __construct($id){$this->id=$id;}function __toString(){echo 'unexpectedCast';return $this->id;}function __destruct(){echo 'drop'.$this->id;}}
 class FirstRowAccess implements \ArrayAccess {public $group;public $id;function __construct($group,$id){$this->group=$group;$this->id=$id;}function offsetExists(mixed $offset):bool{return true;}function offsetGet(mixed $offset):mixed{echo 'read'.$this->id;return $this->group;}function offsetSet(mixed $offset,mixed $value):void{}function offsetUnset(mixed $offset):void{}function __destruct(){echo 'dropAccess'.$this->id;}}
 $warnings=array();\set_error_handler(function($severity,$message)use(&$warnings){$warnings[]=$message;return true;});`
		for _, setup := range setups {
			setup = strings.ReplaceAll(setup, "'group'", group)
			invocation += setup + ` try{$result=firstRows(rows:$rows,keys:$keys);$snapshot=$result;$rowPointers=array();foreach($result as $selected){$rowPointers[]=\is_array($selected)?array(\current($selected),\key($selected)):null;}unset($selected);try{$result[]=array('tail'=>99);$append=true;}catch(\Throwable $error){$append=\get_class($error).':'.$error->getMessage();}$mutated=$snapshot;foreach($mutated as &$selected){if(\is_array($selected)&&\array_key_exists('id',$selected)){$selected['id']='changed';break;}}unset($selected);}catch(\Throwable $error){$result=\get_class($error).':'.$error->getMessage();$snapshot=null;$append=null;$mutated=null;$rowPointers=null;}$inputPointers=array(\current($keys),\key($keys),\current($rows),\key($rows));$keys[]=99;$rows[]=array(` + group + `=>99);echo \serialize(array($snapshot,$result,$mutated,$keys,$rows,isset($external)?$external:null,$warnings,$append,$rowPointers,$inputPointers));$warnings=array();`
		}
		invocation += `echo \serialize(firstRows(array(),array(new FirstObserved('T1'),new FirstObserved('T2'))));echo \serialize(firstRows(array(new FirstObserved('T3'),new FirstObserved('T4')),array()));echo \serialize(firstRows(array(1),array(array(` + group + `=>1,'id'=>'first'),new FirstRowAccess(2,'T5'))));echo \serialize(firstRows(array(1),array(array(` + group + `=>1,'id'=>'first'),array(` + group + `=>1,'id'=>'ignored','extra'=>new FirstObserved('T6')))));`
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(after))
		}
		if string(before) != string(after) {
			t.Errorf("first-match behavior differs context=%d:\n%s\n!=\n%s", context, before, after)
		}
	}
}
