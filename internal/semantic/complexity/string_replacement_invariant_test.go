package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func invariantReplacementFacts(t testing.TB, source string) []ScanFact {
	t.Helper()
	f := scanParse("replace.php", source)
	if len(f.Errors) > 0 {
		t.Fatal(f.Errors)
	}
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f) {
		if fact.Kind == LoopInvariantStringReplacement {
			out = append(out, fact)
		}
	}
	return out
}

func TestInvariantReplacement(t *testing.T) {
	for _, tt := range []struct {
		body string
		want int
	}{
		{`str_replace('a','b',$text);`, 1},
		{`str_replace('a','',$text);`, 1},
		{`str_replace('a','b','');`, 1},
		{`str_replace('','b',$text);`, 0},
		{`str_replace($v,'b',$text);`, 0},
		{`str_replace('a',$v,$text);`, 0},
		{`str_replace('a','b',$text,$count);`, 0},
		{`str_replace(['a'],'b',$text);`, 0},
		{`str_replace('a','b',subject:$text);`, 0},
		{`str_replace(...['a','b',$text]);`, 0},
		{`$text.='x';str_replace('a','b',$text);`, 0},
		{`unknown();str_replace('a','b',$text);`, 0},
		{`continue;str_replace('a','b',$text);`, 0},
		{`str_replace('a','b',$text);continue;`, 1},
		{`if(false){str_replace('a','b',$text);}`, 0},
		{`false ? str_replace('a','b',$text) : "";`, 0},
		{`false && str_replace('a','b',$text);`, 0},
		{`true || str_replace('a','b',$text);`, 0},
		{`if(false){}elseif(true){}else{str_replace('a','b',$text);}`, 0},
		{`str_replace('a','b',$text);break;`, 0},
		{`try{str_replace('a','b',$text);return;}finally{}`, 0},
	} {
		source := `<?php function f(string $text,array $items){foreach($items as$v){` + tt.body + `}}`
		if got := invariantReplacementFacts(t, source); len(got) != tt.want {
			t.Fatal(tt, got)
		}
	}
	for _, source := range []string{
		`<?php function f($items){$text='abc';$copy=$text;foreach($items as$v){str_replace('a','b',$copy);}}`,
		`<?php class C{function f(string $text,$items){foreach($items as$v){str_replace('a','b',$text);}}}`,
		`<?php $f=function(string $text,$items){foreach($items as$v){str_replace('a','b',$text);}};`,
	} {
		if got := invariantReplacementFacts(t, source); len(got) != 1 {
			t.Fatal(source, got)
		}
	}
	for _, source := range []string{
		`<?php namespace N;function str_replace($a,$b,$c){}function f(string $text,$items){foreach($items as$v){str_replace('a','b',$text);}}`,
		`<?php function f(string &$text,$items){foreach($items as$v){str_replace('a','b',$text);}}`,
		`<?php function f($text,$items){foreach($items as$v){str_replace('a','b',$text);}}`,
		`<?php function f(string $text,$items){$alias=&$text;foreach($items as$v){str_replace('a','b',$text);}}`,
		`<?php function f(string $text,$items){$f=function()use(&$text){};foreach($items as$v){str_replace('a','b',$text);}}`,
		`<?php function f(string $text){return str_replace('a','b',$text);}`,
		`<?php function f(string $text,$items){return;foreach($items as$v){str_replace('a','b',$text);}}`,
		`<?php function f(string $text,$items){if(false){foreach($items as$v){str_replace('a','b',$text);}}}`,
		`<?php function f(string $text,$items){if(true){}else{foreach($items as$v){str_replace('a','b',$text);}}}`,

		`<?php function replace(string $s){return str_replace('a','b',$s);}function f(string $text,$items){foreach($items as$v){replace($text);}}`,
	} {
		if got := invariantReplacementFacts(t, source); len(got) != 0 {
			t.Fatal(source, got)
		}
	}
}

func TestInvariantReplacementInput(t *testing.T) {
	for _, tt := range []struct {
		call string
		want bool
	}{
		{`str_replace('a','b','c')`, true},
		{`str_replace('a','','c')`, true},
		{`str_replace('','b','c')`, false},
		{`str_replace('a',[],'c')`, false},
		{`str_replace('a','b')`, false},
		{`unknown('a','b','c')`, false},
	} {
		m, c, e := scanRegressionModel(t, `<?php function probe(){return `+tt.call+`;}`)
		_, _, got := m.invariantReplacementInputs(c, e.(*syntax.FuncCall))
		if got != tt.want {
			t.Fatal(tt, got)
		}
	}
}

func TestInvariantReplacementBudget(t *testing.T) {
	f := scanParse("replace-budget.php", `<?php function f(string $text,$items){foreach($items as$v){`+strings.Repeat(`str_replace('a','b',$text);`, 2500)+`}}`)
	s := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	if !strings.Contains(strings.Join(s.Unknown(f), ";"), "invariant string analysis budget") {
		t.Fatal(s.Unknown(f))
	}
	for _, fact := range s.Facts(f) {
		if fact.Kind == LoopInvariantStringReplacement {
			t.Fatal("partial", fact)
		}
	}
}

func BenchmarkInvariantStringReplacement(b *testing.B) {
	f := scanParse("replace.php", `<?php function f(string $text,$items){foreach($items as$v){str_replace('a','b',$text);}}`)
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	}
}

func TestInvariantInlineCollectionChanges(t *testing.T) {
	for _, call := range []string{`implode(',',[$part])`, `array_filter([$part])`} {
		f := scanParse("inline-array.php", `<?php function f(string $part,$items){foreach($items as$v){`+call+`;$part='changed';}}`)
		for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f) {
			if fact.Kind == LoopInvariantCollectionJoin || fact.Kind == LoopInvariantCollectionFilter {
				t.Fatal("changing inline value", call, fact)
			}
		}
	}
}

func TestInvariantReplacementScalarHintVersion(t *testing.T) {
	f := scanParse("scalar-hint.php", `<?php function f(string $text,$items){foreach($items as$v){str_replace('a','b',$text);}}`)
	for _, tt := range []struct {
		php  phpversion.Version
		want int
	}{{phpversion.PHP53, 0}, {phpversion.PHP70, 1}} {
		found := 0
		for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, tt.php).Facts(f) {
			if fact.Kind == LoopInvariantStringReplacement {
				found++
			}
		}
		if found != tt.want {
			t.Fatal(tt, found)
		}
	}
}
