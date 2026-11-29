package repeatedsubstringsetscan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestPHPDifferential(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setups := []string{
		`$texts=['ushers','mississippi','nomatch'];$patterns=['he','she','his','hers','issi'];`,
		`$texts=['abc','zabc','abcdq'];$patterns=['bc','abcdx'];`,
		`$texts=['aaaaaaaaab','ababababa','ababb'];$patterns=['aaaab','bab','abb'];`,
		`$texts=['xxneedlezz','prefixsuffix','x'];$patterns=['needle','fixs'];`,
		`$texts=substringRawValues();$patterns=['a','b'];`,
		`$texts=['alpha','beta'];$patterns=substringRawValues();`,
		`$external='alpha';$texts=substringRawReferences($external);$patterns=['a','b'];`,
		`$texts=['alpha','beta',''];$patterns=['a','z'];`,
		`$texts=['abc','ab','x',''];$patterns=['ab','abc','ab','a'];`,
		`$texts=['abc',''];$patterns=['','z'];`,
		`$texts=['a','b'];$patterns=['z',''];`,
		`$texts=['alpha','beta'];$patterns=[];`,
		`$texts=[];$patterns=['a','b'];`,
		`$texts=['a'];$patterns=['a','b'];`,
		`$texts=['a','b'];$patterns=['a'];`,
		`$texts=['x'=>'abc',7=>'def',0=>''];$patterns=[8=>'d','q'=>'a'];next($texts);end($patterns);`,
		`$texts=["\0a\xff", "\xffz", "\xc3\xa9", "\x80"];$patterns=["\0", "\xff", "\xc3", "\x80"];`,
		`$texts=[1,true,null,1.5];$patterns=['1',''];`,
		`$texts=['abc','def'];$patterns=[null,1,false];`,
		`$texts=[[], 'abc'];$patterns=['a','b'];`,
		`$texts=['abc','def'];$patterns=[[], 'a'];`,
		`$external='abc';$texts=[&$external,'def'];$patterns=['a','d'];`,
		`$external='a';$texts=['abc','def'];$patterns=[&$external,'d'];`,
		`$texts=[new SubstringObserved('abc'),'def'];$patterns=['a','d'];`,
		`$texts=['abc','def'];$patterns=[new SubstringObserved('a'),'d'];`,
		`$texts=[new SubstringObserved('late'),'def'];$patterns=[];`,
		`$texts=[];$patterns=[new SubstringObserved('late'),'d'];`,
		`$texts=['abc','def'];$patterns=['',new SubstringObserved('late')];`,
		`$texts=[new SubstringThrowing(),'def'];$patterns=['a','d'];`,
		`$texts=['abc','def'];$patterns=[new SubstringThrowing(),'d'];`,
	}
	for _, strict := range []bool{false, true} {
		src := sample
		if strict {
			src = strings.Replace(src, "<?php", "<?php declare(strict_types=1);", 1)
		}
		e := engine(t, phpversion.PHP80)
		fixed := fixing.FixSource(e, "substring.php", []byte(src), fixing.Options{AllowRisky: true})
		if fixed.Applied != 1 {
			t.Fatal("missing fix")
		}
		invoke := `function substringRawValues(){${"1"}="alpha";${"2"}="beta";return get_defined_vars();}function substringRawReferences(&$external){${"1"}=&$external;${"2"}="beta";return get_defined_vars();}class SubstringObserved{function __construct(public $value){}function __toString():string{echo 'cast:'.$this->value.';';return $this->value;}function __destruct(){echo 'drop:'.$this->value.';';}}class SubstringThrowing{function __toString():string{throw new RuntimeException('conversion');}function __destruct(){echo 'drop:throw;';}}$warnings=[];set_error_handler(function($s,$m)use(&$warnings){$warnings[]=$m;return true;});`
		for _, setup := range setups {
			invoke += setup + `try{$result=substringFlags($texts,$patterns);}catch(Throwable $e){$result=get_class($e).':'.$e->getMessage();}$state=[current($texts),key($texts),current($patterns),key($patterns)];echo serialize([$result,$texts,$patterns,$state,isset($external)?$external:null,$warnings]);$warnings=[];unset($texts,$patterns,$result,$state,$external);`
		}
		invoke += `$texts=[];$patterns=[];for($byte=0;$byte<256;$byte++){$texts[]=chr($byte).'tail';$patterns[]=chr($byte);}echo serialize(substringFlags($texts,$patterns));mt_srand(2189);for($case=0;$case<60;$case++){$texts=[];$patterns=[];for($i=0;$i<2+$case%7;$i++){$s='';for($j=0;$j<$case%13;$j++){$s.=chr(mt_rand(0,255));}$texts[]=$s;$patterns[]=substr($s,0,$case%5);}echo serialize(substringFlags($texts,$patterns));}`

		invoke += `mt_srand(9927);for($case=0;$case<1500;$case++){$texts=[];$patterns=[];for($i=0;$i<2+$case%5;$i++){$s='';for($j=0;$j<($case+$i)%25;$j++){$s.=chr(mt_rand(0,3));}$texts[]=$s;}for($i=0;$i<2+$case%7;$i++){$s='';$length=($case%17===0 && $i===0)?0:1+($case+$i)%12;for($j=0;$j<$length;$j++){$s.=chr(mt_rand(0,3));}$patterns[]=$s;}echo serialize(substringFlags($texts,$patterns));}`
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("original: %v %s", err, before)
		}
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(fixed.Source), "<?php")+invoke).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("strict%v: %v\nbefore %s\nafter %s", strict, err, before, after)
		}
	}
}

func TestPHPNamespaceBindings(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	source := strings.Replace(sample, "str_contains(", "\\str_contains(", 1)
	header := `namespace SubstringProof;function count($value){throw new \RuntimeException('count');}function strlen($value){throw new \RuntimeException('strlen');}function ord($value){throw new \RuntimeException('ord');}function is_string($value){throw new \RuntimeException('is_string');}function str_contains($value,$needle){throw new \RuntimeException('starts');}class ReflectionReference{static function fromArrayElement($a,$k){throw new \RuntimeException('reference');}}`
	source = strings.Replace(source, "<?php", "<?php "+header, 1)
	fixed := fixing.FixSource(engine(t, phpversion.PHP80), "namespaced.php", []byte(source), fixing.Options{AllowRisky: true})
	if fixed.Applied != 1 {
		t.Fatal("namespace proof missing")
	}
	invoke := `echo \serialize(substringFlags(['alpha','beta'],['a','z']));$external='alpha';echo \serialize(substringFlags([&$external,'beta'],['a','z']));`
	before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(source, "<?php")+invoke).CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, before)
	}
	after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(fixed.Source), "<?php")+invoke).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("%v %s -> %s", err, before, after)
	}
}
