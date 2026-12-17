package repeatedarraykeymembership

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/testing/phpcache"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestPHPKeyTypes(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setups := []string{
		`$needles=array();$map=array();`,
		`$needles=array('1',1,'0',0,'-1',-1,'01');$map=rawNumericKeys();`,
		`$needles=array('1',1,'0',0,'-1',-1,'01');$map=rawNumericKeys();$map[1]='integer';`,
		`$object=new \stdClass();$object->{'1'}=null;$object->{'01'}=null;$map=(array)$object;$needles=array('1',1,'01');`, `$needles=array(0,'0','');$map=array();`,
		`$needles=array(0,1,-1,'0','1','-1','01','+1','1.0','1e0','-0',' 1','1 ','00','');$map=array(0=>null,1=>false,-1=>true,'01'=>null,'+1'=>null,'1.0'=>null,'1e0'=>null,'-0'=>null,' 1'=>null,'1 '=>null,'00'=>null,''=>null);`,
		`$needles=array(\PHP_INT_MAX,\PHP_INT_MIN,(string)\PHP_INT_MAX,(string)\PHP_INT_MIN,'9223372036854775808','-9223372036854775809');$map=array(\PHP_INT_MAX=>null,\PHP_INT_MIN=>null,'9223372036854775808'=>null,'-9223372036854775809'=>null);`,
		`$needles=array("\0","a\0b","\xFF","é","日本語","1\0");$map=array("\0"=>null,"a\0b"=>new KeyValueObserved('binary'),"\xFF"=>false,'é'=>null,'日本語'=>null,"1\0"=>null);`,
		`$needles=array(true,false,null,0.0,1.0,-1.0,NAN,INF,array(1),new KeyValueObserved('needle'));$map=array(0=>null,1=>null,-1=>null,''=>null);`,
		`$handle=\fopen('php://memory','r+');$needles=array($handle);$map=array(\get_resource_id($handle)=>null);`,
		`$external='01';$needles=array(&$external,'01',1,'1');$map=array('01'=>null,1=>null);`, `$external=null;$needles=array('ref');$map=array('ref'=>&$external);`,
		`$needles=array('object','array','resource');$handle=\fopen('php://memory','r+');$map=array('object'=>new KeyValueObserved('map'),'array'=>array(new KeyValueObserved('nested')),'resource'=>$handle);`,
		`$needles=array('a','b','missing');$map=array('a'=>null,'b'=>null);next($needles);end($map);`, `$needles=array('a','b');$map=array('a'=>null,'b'=>null);end($needles);next($needles);end($map);next($map);`,
		`$cycle=array();$cycle[]=&$cycle;$needles=array($cycle);$map=array('x'=>null);`,
	}
	for _, context := range []int{0, 1, 2} {
		src := sample
		if context != 0 {
			prefix := `namespace KeyProof;function is_int($value){return true;}function is_string($value){return true;}function array_key_exists($key,$array){throw new \RuntimeException('shadowed');}function array_key_first($array){throw new \RuntimeException('shadowed');}`
			if context == 2 {
				prefix += `use function \in_array as present;use function \array_keys as keysOf;`
				src = strings.Replace(src, "in_array(", "present(", 1)
				src = strings.Replace(src, "array_keys(", "keysOf(", 1)
			}
			src = strings.Replace(src, "<?php", "<?php "+prefix, 1)
		}
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("keys.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		ed := got[0].Fixes[0].Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		invocation := `function rawNumericKeys(){${"1"}=42;${"0"}=43;${"-1"}=44;${"01"}=45;return \get_defined_vars();} class KeyValueObserved {public $id;function __construct($id){$this->id=$id;}function __toString(){throw new \RuntimeException('map value inspected');}function __destruct(){echo 'drop'.$this->id;}}$warnings=array();\set_error_handler(function($severity,$message)use(&$warnings){$warnings[]=$message;return true;});`
		for _, setup := range setups {
			invocation += setup + `$result=keyMembership(map:$map,needles:$needles);$pointer=array(\current($result),\key($result),\current($needles),\key($needles),\current($map),\key($map));$result[]=99;$needles[]=99;$map['tail']=99;echo \serialize(array($result,$needles,$map,isset($external)?$external:null,$warnings,$pointer));$warnings=array();`
		}
		invocation += `echo \serialize(keyMembership(array('a'),array('a'=>new KeyValueObserved('T1'),'b'=>new KeyValueObserved('T2'))));echo \serialize(keyMembership(array(new KeyValueObserved('T3'),new KeyValueObserved('T4')),array('a'=>null)));`
		before, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation)
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation)
		if err != nil {
			t.Fatal(err, string(after))
		}
		if string(before) != string(after) {
			t.Errorf("key membership differs context=%d:\n%s\n!=\n%s", context, before, after)
		}
	}
}
