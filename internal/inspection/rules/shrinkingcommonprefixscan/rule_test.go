package shrinkingcommonprefixscan

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

const original = `<?php function common_prefix(array $strings){$prefix=$strings[0];foreach($strings as $string){while(strpos($string,$prefix)!==0){$prefix=substr($prefix,0,-1);}}return $prefix;}`

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: version})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func runPHP(t testing.TB, php, code string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testbudget.Of(30*time.Second))
	defer cancel()
	out, err := exec.CommandContext(ctx, php, "-r", code).CombinedOutput()
	if err != nil {
		t.Fatalf("php: %v %s", err, out)
	}
	return out
}

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "ShrinkingCommonPrefixScan" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestPrefixBehavior(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	got := e.Analyze(syntax.Parse("prefix.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	fixed := original[:edit.Span.Start] + edit.NewText + original[edit.Span.End:]
	f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
	if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
		t.Fatal(fixed, f.Errors)
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	cases := []string{
		`array()`, `array('')`, `array('abc')`, `array('abcd','ab','abc')`, `array('same','same','same')`, `array('abc','xbc')`, `array('0','00','01')`, `array('00','0')`, `array('0','1')`, `array("\0a","\0b")`, `array("a\0x","a\0y")`, `array("\xc3\xa9a","\xc3\xa8b")`, `array("é漢🙂","é漢x")`, `array(str_repeat('a',2048),'b')`,
		`array(123)`, `array(123,12)`, `array(true,true)`, `array(false,false)`, `array(null,'a')`, `array('ab',null)`, `array(1.25,1.2)`, `array('abc',array())`, `array(array(),'abc')`, `array(new stdClass)`, `array('',new stdClass)`, `array('',new StringInput(1,'abc'),new StringInput(2,'abd'))`, `array('abc','xyz',new StringInput(3,'zzz'))`, `array(new StringInput(4,'abc'),new StringInput(5,'abc'))`, `array(new StringInput(6,'abcd'),'ab')`, `array('',new ThrowingInput(7))`,
		`array(&$cell,'ab')`, `array(1=>'abc')`, `array(1=>'ab',0=>'abc')`, `array('x'=>'abc',0=>'abd')`, `array('00'=>'abc','01'=>'ab')`, `null`, `new stdClass`, `123`,
	}
	setup := `;class StringInput{public $id;public $text;function __construct($id,$text){$this->id=$id;$this->text=$text;}function __toString(){echo 'cast'.$this->id;return $this->text;}function __destruct(){echo 'drop'.$this->id;}}class ThrowingInput{public $id;function __construct($id){$this->id=$id;}function __toString(){echo 'cast'.$this->id;throw new RuntimeException('cast failed');}function __destruct(){echo 'drop'.$this->id;}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell='abc';$cases=array(` + strings.Join(cases, ",") + `);$all=implode('',array_map('chr',range(0,255)));$cases[]=array($all,$all.'x',$all.'y');$cases[]=array($all.'x',$all.'y');mt_srand(251);for($case=0;$case<200;$case++){$base='';$length=mt_rand(0,24);for($i=0;$i<$length;$i++){$base.=chr(mt_rand(0,255));}$list=array();$rows=mt_rand(1,8);for($row=0;$row<$rows;$row++){$text=$base;$suffix=mt_rand(0,12);for($i=0;$i<$suffix;$i++){$text.=chr(mt_rand(0,255));}if($case%3===0&&$row===$rows-1){$text=substr($text,0,intdiv(strlen($base),2));}$list[]=$text;}$cases[]=$list;}foreach($cases as $case){try{echo serialize(invoke($case));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array($cases,$cell));echo serialize(common_prefix(array('',new StringInput(10,'abc'),new StringInput(11,'abd'))));`
	prefix := `function invoke($v){return common_prefix($v);} `
	before := runPHP(t, php, prefix+strings.TrimPrefix(original, "<?php ")+setup)
	after := runPHP(t, php, prefix+strings.TrimPrefix(fixed, "<?php ")+setup)
	if string(before) != string(after) {
		t.Fatalf("before %q after %q", before, after)
	}
}

func BenchmarkCommonPrefix(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
