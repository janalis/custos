package repeatedprefixsetcount

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

func runPHP(t testing.TB, php, code string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testbudget.Of(30*time.Second))
	defer cancel()
	out, err := exec.CommandContext(ctx, php, "-n", "-r", code).CombinedOutput()
	if err != nil {
		if len(out) > 4000 {
			out = out[len(out)-4000:]
		}
		t.Fatalf("php %v %s", err, out)
	}
	return string(out)
}

func TestSuffixTrieRuntime(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setup := `class StringInput{public $id;public $value;function __construct($id,$value){$this->id=$id;$this->value=$value;}function __toString(){echo 'cast'.$this->id;return $this->value;}function __destruct(){echo 'drop'.$this->id;}}class ChangingInput extends StringInput{function __toString(){global $cell;echo 'change'.$this->id;$cell='changed';return $this->value;}}class ThrowingInput extends StringInput{function __toString(){echo 'throw'.$this->id;throw new \RuntimeException('conversion');}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell='tail';$pattern='tail';$cases=[
 [['abacus','zzz'],['','ab','ab']],
 [[],[]],[[''],['']],[['tail'],['ail','x']],[['tail','x'],['ail']],[['abc','xyz'],['','z']],[['','x'],['a','b']],[['','x'],['','']],
 [['abc','abd','abc','x'],['bc','bd','bc','missing']],[['0','10','01','-0','001'],['0','01']],[['i:0','s:0'],[':0',':1']],[['é漢🙂','é漢x'],['🙂','漢x']],[['a'.chr(0).'b',chr(255).chr(0)], [chr(0).'b',chr(255).chr(0)]],
 [['a'=> 'tail',7=>'fail'],['z'=>'ail',9=>'no']],[[&$cell,'x'],['tail','x']],[['tail','x'],[&$pattern,'x']],[['tail','x'],[&$pattern,&$pattern]],
 [[1,'tail'],['1','ail']],[['tail','x'],[1,'ail']],[[null,true,false,1.25],['','5']],[[NAN,INF],['N','F']],[['tail','x'],[null,false]],
 [[[1],'tail'],['1','ail']],[['tail','x'],[[1],'ail']],[[new \stdClass,'x'],['a','b']],[['a','b'],[new \stdClass,'x']],
 [[new StringInput(1,'tail'),'x'],['ail','x']],[['tail','x'],[new StringInput(2,'ail'),'x']],[[new ChangingInput(3,'tail'),'x'],[&$cell,'x']],[[new ThrowingInput(4,'tail'),'x'],['ail','x']],
 [[fopen('php://memory','r'),'x'],['a','b']]
 ];$bytes='';for($i=0;$i<256;$i++){$bytes.=chr($i);}$cases[]=[[$bytes,$bytes.'x'],[$bytes,chr(255)]];$cases[]=[[$bytes,$bytes.'x'],['','not there']];mt_srand(1031);for($case=0;$case<1500;$case++){$texts=[];$needles=[];for($i=0,$n=mt_rand(0,12);$i<$n;$i++){$text='';for($j=0,$length=mt_rand(0,28);$j<$length;$j++){$text.=chr(mt_rand(0,255));}$texts[$i%2?'s'.$i:$i*3]=$text;}for($i=0,$n=mt_rand(0,12);$i<$n;$i++){if($texts&&$i%2===0){$text=array_values($texts)[mt_rand(0,count($texts)-1)];$start=mt_rand(0,\strlen($text));$needle=\substr($text,0,$start);}else{$needle='';for($j=0,$length=mt_rand(0,8);$j<$length;$j++){$needle.=chr(mt_rand(0,255));}}$needles[$i%2?'n'.$i:$i*3]=$needle;}$cases[]=[$texts,$needles];}foreach($cases as $case){try{$out=INVOKE($case[0],$case[1]);echo serialize([$out,key($out),current($out)]);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cases,$cell,$pattern]);try{echo serialize(INVOKE([new StringInput(10,'tail'),new StringInput(11,'fail')],['ail','no']));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}`
	for _, variant := range []string{"function", "method", "closure", "strict", "namespace"} {
		src := sample
		invoke := "prefix_count"
		switch variant {
		case "method":
			src = strings.Replace(src, "function prefix_count", "class Worker {public function prefix_count", 1) + "}"
			invoke = "(new Worker)->prefix_count"
		case "closure":
			src = strings.Replace(src, "function prefix_count", "$prefix_count=function", 1) + ";"
			invoke = "$prefix_count"
		case "strict":
			src = strings.Replace(src, "<?php ", "<?php declare(strict_types=1); ", 1)
		case "namespace":
			src = strings.Replace(src, "str_starts_with(", "prefix_test(", 1)
			src = strings.Replace(src, "<?php ", `<?php namespace TrieShadow; use function \str_starts_with as prefix_test; function str_starts_with($a,$b){throw new \RuntimeException('shadow');} function ord($v){throw new \RuntimeException('shadow');} function strlen($v){throw new \RuntimeException('shadow');} `, 1)
		}
		fixed := rewritten(t, src)
		program := "ob_start();" + strings.ReplaceAll(setup, "INVOKE", invoke) + "$captured=ob_get_clean();echo \\hash('sha256',$captured);"
		before := runPHP(t, php, strings.TrimPrefix(src, "<?php ")+program)
		after := runPHP(t, php, strings.TrimPrefix(fixed, "<?php ")+program)
		if before != after {
			t.Fatalf("%s before %q after %q", variant, before, after)
		}
	}
}
