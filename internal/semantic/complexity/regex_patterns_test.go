package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func regexCheck(t *testing.T, src string, kind ScanKind, want int) {
	t.Helper()
	f := syntax.ParseBest("r.php", []byte(src), syntax.Options{})
	if len(f.Errors) > 0 {
		t.Fatal(src, f.Errors)
	}
	all, _ := regexFacts([]*syntax.File{f}, nil, phpversion.PHP84, nil)
	facts := all[f.Path]
	count := 0
	for _, fact := range facts {
		if fact.Kind == kind {
			count++
		}
	}
	if count != want {
		t.Fatal(src, count, want, facts)
	}
}

func TestRegexLiteralSinks(t *testing.T) {
	for _, s := range []string{`<?php preg_replace(['/([A-Z]+)([A-Z][a-z])/','/x/'],'x',$s);`, `<?php preg_replace_callback_array(['/([A-Z]+)([A-Z][a-z])/' => fn($m)=>'x'],$s);`, `<?php function f($s){return \preg_match('/[a-z]+[a-z][A-Z]/',$s);}`} {
		regexCheck(t, s, RegexRestartBacktracking, 1)
	}
	for _, s := range []string{`<?php preg_match('/[A-Z](?=[A-Z][a-z])/',$s);`, `<?php namespace X;function preg_match($a,$b){} preg_match('/[A-Z]+[A-Z][a-z]/',$s);`, `<?php preg_match('/[A-Z]+[A-Z][a-z]/');`, `<?php preg_match('/[A-Z]+[A-Z][a-z]/',$s,$m,0,0,1);`, `<?php preg_match($p,$s);`, `<?php preg_match();`, `<?php preg_match(pattern:'/x/',subject:$s);`, `<?php other('/[A-Z]+[A-Z][a-z]/',$s);`, `<?php preg_replace([$p],'x',$s);`, `<?php preg_replace([...$patterns],'x',$s);`, `<?php preg_replace([&$p],'x',$s);`} {
		regexCheck(t, s, RegexRestartBacktracking, 0)
	}
}

const generated = `<?php function scan($parts,$s){$p='/';foreach($parts as$x){$p.='.*';}$p.='/';return preg_match($p,$s);}`

func TestGeneratedRegexConsumers(t *testing.T) {
	for _, s := range []string{generated, strings.Replace(generated, `$p.='.*';`, `$p=$p.'.*';`, 1), `<?php function build($parts){$p='/';foreach($parts as$x){$p.='.*';}return $p.'/';}preg_match(build($parts),$s);`, `<?php class B{static function build($parts){$p='/';foreach($parts as$x){$p.='.*';}return $p.'/';}}preg_match(B::build($parts),$s);`, `<?php function f($s){$p='.*'.'.*';return preg_match($p,$s);}`, strings.Replace(generated, `$p.='.*';`, `$p.=$escape?'\\*':($strict?'[^/]*':'.*');`, 1), strings.Replace(generated, `$p.='.*';`, `if(str_ends_with($p,'.*')){$p.='.*';}`, 1), strings.Replace(generated, `$p.='.*';`, `if(true){$p.='.*';}`, 1)} {
		regexCheck(t, s, GeneratedRegexWildcardOverlap, 1)
	}
	for _, s := range []string{strings.Replace(generated, `return preg_match($p,$s);`, `return $p;`, 1), strings.Replace(generated, `$p.='.*';`, `$p='/';$p.='.*';`, 1), strings.Replace(generated, `$p.='.*';`, `$p.='\\*';`, 1), strings.Replace(generated, `$p.='.*';`, `$p.='[^/]*';`, 1), strings.Replace(generated, `$p.='.*';`, `if(!str_ends_with($p,'.*')){$p.='.*';}`, 1), strings.Replace(generated, `$p.='.*';`, `if($escape||$strict||!str_ends_with($p,'.*')){$p.=$escape?'\\*':($strict?'[^/]*':'.*');}`, 1), strings.Replace(generated, `$p.='.*';`, `if(str_ends_with($p,'.*')){}else{$p.='.*';}`, 1), strings.Replace(generated, `$p.='.*';`, `if(false){$p.='.*';}`, 1), strings.Replace(generated, `$p.='.*';`, `$p.='.*';$p.='x';`, 1), strings.Replace(generated, `$p.='/';`, `$p='/safe/';`, 1), strings.Replace(generated, `$p.='.*';`, `$alias=&$p;$p.='.*';`, 1), strings.Replace(generated, `$p.='/';`, `$p=preg_quote($p);`, 1), `<?php function b(){return '.*'.'.*';}preg_match(b()?'fixed':'alsofixed',$s);`, `<?php function b(){return '.*'.'.*';}preg_replace_callback_array(['/x/'=>b()],$s);`, `<?php $p='.*'.'.*';preg_match('/fixed/',$p);`, `<?php function arbitrary($parts){$p='/';foreach($parts as$x){$p.='.*';}return '/^'.$p.'$/';}`} {
		regexCheck(t, s, GeneratedRegexWildcardOverlap, 0)
	}
}

func TestRegexPropertyBuilderPath(t *testing.T) {
	s := `<?php class B{static function make($parts){$p='/';foreach($parts as$x){$p.='.*';}return $p.'/';}}abstract class ParentFilter{protected $patterns=[];function __construct($parts){$this->patterns[]=$this->toRegex($parts);}function accept($s){foreach($this->patterns as$p){preg_match($p,$s);}}abstract protected function toRegex($parts);}class ChildFilter extends ParentFilter{protected function toRegex($parts){return $parts?'/x/':B::make($parts);}}`
	regexCheck(t, s, GeneratedRegexWildcardOverlap, 1)
	regexCheck(t, strings.Replace(s, `preg_match($p,$s);`, `strlen($p);`, 1), GeneratedRegexWildcardOverlap, 0)
}

func BenchmarkRegexFacts(b *testing.B) {
	f := syntax.ParseBest("b.php", []byte(generated), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		regexFacts([]*syntax.File{f}, nil, phpversion.PHP84, nil)
	}
}
