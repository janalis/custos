package sortusedforbyteanagramcheck

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php function anagrams(string $left,string $right){$a=str_split($left);$b=str_split($right);sort($a,SORT_STRING);sort($b,SORT_STRING);return $a===$b;}`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func rewritten(t testing.TB, s string) string {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(s), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(s, got)
	}
	e := got[0].Fixes[0].Edits()[0]
	return s[:e.Span.Start] + e.NewText + s[e.Span.End:]
}

func TestScopes(t *testing.T) {
	r := New()
	if r.ID() != "SortUsedForByteAnagramCheck" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	for _, s := range []string{sample, strings.Replace(sample, "function anagrams", "class C{function anagrams", 1) + "}", strings.Replace(sample, "function anagrams", "$f=function", 1) + ";", strings.Replace(sample, "$a===$b", "$b===$a", 1), strings.Replace(sample, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		fixed := rewritten(t, s)
		f := syntax.ParseBest("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) > 0 || len(engine(t, phpversion.PHP80).Analyze(f)) > 0 {
			t.Fatal(fixed, f.Errors)
		}
	}
}

func TestGuards(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	for _, c := range [][2]string{
		{"function anagrams", "function &anagrams"}, {"string $left", "string &$left"}, {"string $left", "string ...$left"}, {"string $left", "string $left=''"}, {"string $left", "$left"}, {"string $left", "array $left"}, {"$right", "$left"}, {"$a=", "$left="}, {"$a=str_split($left);", "echo 1;"}, {"$a=str_split($left);", "$a=&$left;"}, {"$a=str_split($left);", "str_split($left);"}, {"str_split($left)", "str_split($right)"}, {"str_split($left)", "str_split($left,1)"}, {"str_split($left)", "str_split(string:$left)"}, {"str_split($left)", "str_split(...$left)"}, {"str_split($left)", "other($left)"}, {"str_split($left)", "1"}, {"sort($a,SORT_STRING);", "echo 1;"}, {"sort($a,SORT_STRING);", "$x=1;"}, {"sort($a,SORT_STRING);", "sort($a);"}, {"sort($a,SORT_STRING);", "sort($b,SORT_STRING);"}, {"SORT_STRING", "SORT_NUMERIC"}, {"return $a===$b;", "echo 1;"}, {"return $a===$b;", "return true;"}, {"$a===$b", "$a==$b"}, {"$a===$b", "$a===$left"}, {"$left", "$_GET"}, {"$a=str_split($left);", "/*keep*/$a=str_split($left);"},
	} {
		s := strings.Replace(sample, c[0], c[1], 1)
		f := syntax.ParseBest("guard.php", []byte(s), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(s, f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatal(s, got)
		}
	}
	for _, s := range []string{sample + "function observed(){return __LINE__;}", strings.Replace(sample, "<?php ", "<?php declare(ticks=1); ", 1), "<?php function f(){}", strings.Replace(sample, "function anagrams", "class C{function &anagrams", 1) + "}"} {
		if got := e.Analyze(syntax.ParseBest("skip.php", []byte(s), syntax.Options{})); len(got) > 0 {
			t.Fatal(s, got)
		}
	}
	for _, use := range []string{"&$unused", "$a"} {
		s := strings.Replace(sample, "function anagrams", "$f=function", 1) + ";"
		s = strings.Replace(s, "){", ")use("+use+"){", 1)
		if got := e.Analyze(syntax.ParseBest("use.php", []byte(s), syntax.Options{})); len(got) > 0 {
			t.Fatal(s, got)
		}
	}
	s := strings.Replace(sample, "function anagrams", "$f=function", 1) + ";"
	rewritten(t, strings.Replace(s, "){", ")use($unused){", 1))
	s = strings.Replace(s, "function(", "function &(", 1)
	if got := e.Analyze(syntax.ParseBest("ref.php", []byte(s), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
	if got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) > 0 {
		t.Fatal(got)
	}
}

func TestDifferential(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("PHP unavailable")
	}
	fixed := rewritten(t, sample)
	program := strings.TrimPrefix(strings.Replace(sample, "function anagrams", "function before", 1), "<?php ") + strings.TrimPrefix(strings.Replace(fixed, "function anagrams", "function after", 1), "<?php ") + `$cases=[['',''],['','x'],['ab','ba'],['aab','abb'],['01','10'],["a\0b","b\0a"],["é漢","漢é"]];$all='';for($i=0;$i<256;$i++)$all.=chr($i);$cases[]=[$all,strrev($all)];mt_srand(213);for($i=0;$i<5000;$i++){$a='';$b='';for($j=0,$n=mt_rand(0,64);$j<$n;$j++){$a.=chr(mt_rand(0,255));$b.=chr(mt_rand(0,255));}$cases[]=[$a,$i%2?strrev($a):$b];}foreach($cases as $case){if(before($case[0],$case[1])!==after($case[0],$case[1]))throw new Exception('mismatch');}echo 'ok';`
	out, err := exec.Command(php, "-n", "-r", program).CombinedOutput()
	if err != nil || string(out) != "ok" {
		t.Fatal(err, string(out))
	}
}

func BenchmarkAnagram(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("b.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestNonVariableSplitTarget(t *testing.T) {
	s := strings.Replace(sample, "$a=str_split", "$a[0]=str_split", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(s), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}
