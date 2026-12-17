package handwrittenquadraticsort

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
	for _, descending := range []bool{false, true} {
		src := sample
		if descending {
			src = strings.ReplaceAll(src, " > ", " < ")
		}
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("sort.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		edit := got[0].Fixes[0].Edits()[0]
		out := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
		for _, setup := range []string{
			`$input = array();`, `$input = array(1);`, `$input = array(3,1,2,1);`, `$input = array(PHP_INT_MAX,0,PHP_INT_MIN);`, `$input = array(1,"1",0,"0");`, `$input = array(1.5,1.0,0.0);`, `$input = array(true,false,null);`, `$input = array("z","a","20","2");`, `$input = array(1=>2,3=>1);`, `$input = array('first'=>2,'second'=>1);`, `$input = array(array(2),array(1));`,
			`$input = array(new BubbleObserved(3),new BubbleObserved(1),new BubbleObserved(2));`,
			`$input = array(1, new BubbleObserved(3), new BubbleObserved(2));`,
			`$external=3; $input=array(&$external,1,2);`, `$external=1; $input=array(3,&$external,2);`, `$external=2; $input=array(&$external,1,&$external);`,
		} {
			invocation := `class BubbleObserved { public $id; function __construct($id){$this->id=$id;} function __destruct(){echo 'drop'.$this->id;} } error_reporting(0); ` + setup + ` $result=ordered($input);echo serialize(array($result,$input,isset($external)?$external:null));`
			before, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation)
			if err != nil {
				t.Fatal(setup, err, string(before))
			}
			after, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation)
			if err != nil {
				t.Fatal(setup, err, string(after))
			}
			if string(before) != string(after) {
				t.Errorf("descending=%v %s: %s != %s", descending, setup, before, after)
			}
		}
	}
}
