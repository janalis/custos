package repeatedsuffixsearch

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/testing/phpcache"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestPHPSuffixes(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setups := []string{
		`$text='';$needles=array();`, `$text='aaaa';$needles=array('aa','a','aaa');`, `$text='';$needles=array('a',"\0");`, `$text='a';$needles=array('a','b');`, `$text='abacaba';$needles=array('a','b','c','a');`,
		`$text='';$needles=array();for($i=0;$i<256;$i++){$byte=\chr($i);$text.=$byte;$needles[]=$byte;}`,
		`$text='';$needles=array();for($i=255;$i>=0;$i--){$text.=\chr($i);}$text.=$text;for($i=0;$i<256;$i++){$needles[]=\chr($i);}`,
		`$text="a\0b\0a";$needles=array("\0",'a','b');`, `$text="é日本語";$needles=array("\xC3","\xA9","\xE6","\x97");`, `$text="é日本語";$needles=array('é','日','本',"\xC3");`, `$text="\xFF\xFE\x80\xC0";$needles=array("\x80","\xFF","\x00");`,
		`$text='a long text';$needles=array('','long','missing');`, `$text='';$needles=array('');`, `$text='6510';$needles=array(65,1,0,true,false,null);`, `$text='ab';$needles=array(array(1));`,
		`$text='ab';$needles=array('a',new NeedleObserved('b'),'c');`, `$text='ab';$needles=array(new NeedleFailure());`,
		`$external='a';$text='ab';$needles=array(&$external,'b');`, `$external='a';$text='ab';$needles=array('b',&$external);`, `$external='a';$text='ab';$mutator=new NeedleMutator($external);$needles=array(&$external,$mutator,&$external);`,
		`$text='ab';$needles=array('first'=>'b',5=>'a','next'=>'b');`, `$text='ab';$needles=array('b','a');next($needles);`, `$text='ab';$needles=array('b','a');end($needles);next($needles);`,
		`$text='abc';$handle=\fopen('php://memory','r+');$needles=array('a',$handle);`,
	}
	for _, prefix := range []string{"", `declare(strict_types=1);`, `namespace SuffixProof; function str_ends_with($a,$b){throw new \RuntimeException('shadowed');} function is_string($v){return false;} class ReflectionReference {static function fromArrayElement($a,$k){throw new \RuntimeException('shadowed');}}`, `namespace SuffixProof; use function \strrpos as lastOccurrence; use function \strlen as length; function strrpos($a,$b){return 0;} function strlen($s){return 0;}`} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if strings.Contains(prefix, "lastOccurrence") {
			src = strings.ReplaceAll(src, "strrpos($text, $needle)", "lastOccurrence($text, $needle)")
			src = strings.ReplaceAll(src, "strlen($text)", "length($text)")
			src = strings.ReplaceAll(src, "strlen($needle)", "length($needle)")
		}

		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("search.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		ed := got[0].Fixes[0].Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		invocation := `class NeedleObserved {public $id;function __construct($id){$this->id=$id;}function __toString(){echo 'cast'.$this->id;return $this->id;}function __destruct(){echo 'drop'.$this->id;}}
 class NeedleFailure {function __toString(){echo 'castFail';throw new \RuntimeException('conversion');}function __destruct(){echo 'dropFail';}}
 class NeedleMutator {public $cell;function __construct(&$cell){$this->cell=&$cell;}function __toString(){$this->cell='b';return 'a';}}
 $warnings=array();\set_error_handler(function($severity,$message)use(&$warnings){$warnings[]=$message;return true;});`
		for _, setup := range setups {
			invocation += setup + ` try{$result=suffixes($text,$needles);$pointer=array(\current($result),\key($result));$result[]=99;}catch(\Throwable $error){$result=\get_class($error).':'.$error->getMessage();$pointer=null;}echo \serialize(array($result,$text,$needles,isset($external)?$external:null,$warnings,\current($needles),\key($needles),$pointer));$warnings=array();`
		}
		before, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation)
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation)
		if err != nil {
			t.Fatal(err, string(after))
		}
		if string(before) != string(after) {
			t.Errorf("suffix behavior differs in %q:\n%s\n!=\n%s", prefix, before, after)
		}
	}
}
