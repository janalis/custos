package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func digestFacts(t testing.TB, source string) []ScanFact {
	t.Helper()
	f := scanParse("digest.php", source)
	if len(f.Errors) > 0 {
		t.Fatal(f.Errors)
	}
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f) {
		if fact.Kind == LoopInvariantStringDigest {
			out = append(out, fact)
		}
	}
	return out
}

func TestInvariantDigest(t *testing.T) {
	for _, tt := range []struct {
		body string
		want int
	}{
		{`md5($text);`, 1},
		{`sha1($text);`, 1},
		{`md5('');`, 1},
		{`sha1('abc');`, 1},
		{`md5($text,true);`, 0},
		{`sha1();`, 0},
		{`md5(string:$text);`, 0},
		{`md5(...[$text]);`, 0},
		{`$text.='x';md5($text);`, 0},
		{`unknown();md5($text);`, 0},
		{`continue;md5($text);`, 0},
		{`md5($text);break;`, 0},
		{`md5($text);continue;`, 1},
		{`try{md5($text);return;}finally{}`, 0},
		{`foreach(md5($text) as$x){}`, 1},
	} {
		source := `<?php function f(string $text,array $items){foreach($items as$v){` + tt.body + `}}`
		if got := digestFacts(t, source); len(got) != tt.want {
			t.Fatal(tt, got)
		}
	}
	for _, source := range []string{
		`<?php function f($items){$text='x';$copy=$text;foreach($items as$v){sha1($copy);}}`,
		`<?php class C{function f(string $text,$items){foreach($items as$v){sha1($text);}}}`,
		`<?php $f=function(string $text,$items){foreach($items as$v){sha1($text);}};`,
	} {
		if got := digestFacts(t, source); len(got) != 1 {
			t.Fatal(source, got)
		}
	}
	for _, source := range []string{
		`<?php namespace N;function md5($s){}function f(string $text,$items){foreach($items as$v){md5($text);}}`,
		`<?php function f(string &$text,$items){foreach($items as$v){md5($text);}}`,
		`<?php function f($text,$items){foreach($items as$v){md5($text);}}`,
		`<?php function f(string $text,$items){$alias=&$text;foreach($items as$v){md5($text);}}`,
		`<?php function f(string $text,$items){$f=function()use(&$text){};foreach($items as$v){md5($text);}}`,
		`<?php function f(string $text){return md5($text);}`,
		`<?php function digest(string $s){return md5($s);}function f(string $text,$items){foreach($items as$v){digest($text);}}`,
	} {
		if got := digestFacts(t, source); len(got) != 0 {
			t.Fatal(source, got)
		}
	}
}

func TestDigestInputProof(t *testing.T) {
	for _, tt := range []struct {
		call string
		want bool
	}{
		{`md5('x')`, true}, {`sha1('x')`, true}, {`strlen('x')`, false}, {`md5('x',true)`, false},
	} {
		m, c, e := scanRegressionModel(t, `<?php function probe(){return `+tt.call+`;}`)
		_, _, got := m.digestInputs(c, e.(*syntax.FuncCall))
		if got != tt.want {
			t.Fatal(tt, got)
		}
	}
}

func TestDigestBudget(t *testing.T) {
	f := scanParse("digest-budget.php", `<?php function f(string $text,$items){foreach($items as$v){`+strings.Repeat(`md5($text);`, 2500)+`}}`)
	s := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	if !strings.Contains(strings.Join(s.Unknown(f), ";"), "invariant string analysis budget") {
		t.Fatal(s.Unknown(f))
	}
	for _, fact := range s.Facts(f) {
		if fact.Kind == LoopInvariantStringDigest {
			t.Fatal("partial", fact)
		}
	}
}

func BenchmarkInvariantStringDigest(b *testing.B) {
	f := scanParse("digest.php", `<?php function f(string $text,$items){foreach($items as$v){md5($text);}}`)
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	}
}
