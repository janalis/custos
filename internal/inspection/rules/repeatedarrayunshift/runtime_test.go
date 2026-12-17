package repeatedarrayunshift

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/testing/phpcache"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	findings := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("drain.php", []byte(sample), syntax.Options{}))
	if len(findings) != 1 || len(findings[0].Fixes) != 1 {
		t.Fatal(findings)
	}
	ed := findings[0].Fixes[0].Edits()[0]
	out := sample[:ed.Span.Start] + ed.NewText + sample[ed.Span.End:]
	for _, setup := range []string{
		`$input=array();`, `$input=array(1,2,3);next($input);`, `$input=array(1,2,3);end($input);`, `$input=array(1,2,3);end($input);next($input);`, `$input=array(1);`, `$input=array(1,2,3);`, `$input=array(3,1,3);`, `$input=array('a'=>1,'b'=>2);`, `$input=array(2=>1,5=>2);`, `$input=array(2=>1,'a'=>2,8=>3,'b'=>4);`, `$input=array(0,1,'1',true,false,null,1.5,NAN,INF,-0.0,PHP_INT_MIN,PHP_INT_MAX);`,
		`$input=array(1,2,3);unset($input[2]);`, `$input=array(1,2,3);unset($input[1]);`, `$input=array(1,2,3);unset($input[2]);$input[]=4;`,
		`$input=array(new PrependObserved(1),new PrependObserved(2));`, `$input=array(1,new PrependObserved(1),2);`, `$input=array(array(1),array(2));`,
		`$external=3;$input=array(&$external,1,2);`, `$external=2;$input=array(1,&$external,3);`, `$external=2;$input=array(&$external,1,&$external);`, `$handle=fopen('php://memory','r+');$input=array(1,$handle,2);`,
	} {
		invocation := `class PrependObserved {public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}} error_reporting(0);` + setup + ` $result=reversed($input);$pointer=array(current($result),key($result),current($input),key($input));$result[]=99;$refs=array();foreach($result as $key=>$value){$refs[]=\ReflectionReference::fromArrayElement($result,$key)!==null;}echo serialize(array($result,$input,isset($external)?$external:null,$refs,$pointer));`
		before, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(sample, "<?php")+invocation)
		if err != nil {
			t.Fatal(setup, err, string(before))
		}
		after, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation)
		if err != nil {
			t.Fatal(setup, err, string(after))
		}
		if string(before) != string(after) {
			t.Errorf("%s: %s != %s", setup, before, after)
		}
	}
}
