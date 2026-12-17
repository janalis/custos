package repeatedstringprepend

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
	findings := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("prepend.php", []byte(sample), syntax.Options{}))
	if len(findings) != 1 || len(findings[0].Fixes) != 1 {
		t.Fatal(findings)
	}
	ed := findings[0].Fixes[0].Edits()[0]
	out := sample[:ed.Span.Start] + ed.NewText + sample[ed.Span.End:]
	for _, setup := range []string{
		`$input=array();`, `$input=array('');`, `$input=array('one','two','three');`, `$input=array('a','','b','');`, `$input=array('first'=>'a','second'=>'b');`, `$input=array(2=>'a',5=>'b');`, `$input=array(2=>'a','key'=>'b',9=>'c');`,
		`$input=array("a\0b", "\xFF\xFE", "\r\n", "é", "日本語");`, `$input=array('a','b','c');next($input);`, `$input=array('a','b','c');end($input);next($input);`,
		`$input=array(1,0,true,false,null,1.5,NAN,INF);`, `$input=array(array(1),'middle',array(2));`,
		`$input=array(new StringObserved('a'),new StringObserved('b'));`, `$input=array('first',new StringObserved('a'),'last');`, `$input=array(new StringFailure());`,
		`$external='before';$input=array(&$external,'b');`, `$external='before';$input=array('a',&$external,'b');`, `$external='before';$input=array(&$external,'b',&$external);`,
		`$external='before';$mutator=new StringMutator($external);$input=array(&$external,$mutator);`, `$external='before';$mutator=new StringMutator($external);$input=array($mutator,&$external);`,
		`$handle=fopen('php://memory','r+');$input=array('a',$handle,'b');`,
		`$external=new StringObserved('x');$mutator=new StringMutator($external);$input=array(&$external,$mutator,new StringObserved('y'));`,
	} {
		invocation := `class StringObserved {public $id;function __construct($id){$this->id=$id;}function __toString(){echo 'cast'.$this->id;return $this->id;}function __destruct(){echo 'drop'.$this->id;}}
 class StringFailure {function __toString(){echo 'castFail';throw new \RuntimeException('conversion');}function __destruct(){echo 'dropFail';}}
 class StringMutator {public $cell;function __construct(&$cell){$this->cell=&$cell;}function __toString(){$this->cell='changed';return 'mutated';}}
 $warnings=array();set_error_handler(function($severity,$message)use(&$warnings){$warnings[]=$message;return true;});` + setup + ` try{$result=base64_encode(joined($input));}catch(\Throwable $error){$result=get_class($error).':'.$error->getMessage();}echo serialize(array($result,$input,isset($external)?$external:null,$warnings,current($input),key($input)));`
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
