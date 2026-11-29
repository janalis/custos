package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func splitFactsFor(t testing.TB, source string) []ScanFact {
	t.Helper()
	f := scanParse("split.php", source)
	if len(f.Errors) > 0 {
		t.Fatal(f.Errors)
	}
	all := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	out := []ScanFact{}
	for _, fact := range all {
		if fact.Kind == LoopInvariantStringSplit {
			out = append(out, fact)
		}
	}
	return out
}

func TestInvariantSplitting(t *testing.T) {
	for _, source := range []string{
		`<?php function f(string $text,array $items){foreach($items as$item){$parts=explode(',',$text);echo count($parts);}}`,
		`<?php function f(string $text,array $items){foreach($items as$item){explode(',',$text,0);}}`,
		`<?php function f(string $text,array $items){foreach($items as$item){explode(',',$text,-1);}}`,
		`<?php function f(string $text,array $items){foreach($items as$item){str_split($text);}}`,
		`<?php function f(string $text,array $items){foreach($items as$item){str_split($text,2);}}`,
		`<?php function f(array $items){$text='a,b';$copy=$text;foreach($items as$item){explode(',',$copy);}}`,
		`<?php class C{function f(string $text,array $items){foreach($items as$item){explode(',',$text);}}}`,
		`<?php $f=function(string $text,array $items){foreach($items as$item){explode(',',$text);}};`,
		`<?php function f(string $text,array $items){foreach($items as$item){foreach(explode(',',$text)as$part){echo $part;}}}`,
		`<?php function f(array $items){foreach($items as$item){explode(',','a,b');}}`,
	} {
		if got := splitFactsFor(t, source); len(got) != 1 {
			t.Fatal(source, got)
		}
	}
}

func TestInvariantSplitExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function f($text,$items){foreach($items as$item){explode(',',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$item){$text.='x';explode(',',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$text){explode(',',$text);}}`,
		`<?php function f(string &$text,$items){foreach($items as$item){explode(',',$text);}}`,
		`<?php function &f(string $text,$items){foreach($items as$item){explode(',',$text);}}`,
		`<?php function f(string $text,$items){$other=&$text;foreach($items as$item){explode(',',$text);}}`,
		`<?php function f(string $text,$items){$fn=function()use(&$text){};foreach($items as$item){explode(',',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$item){unknown();explode(',',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$item){unknown($text);explode(',',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$item){explode('',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$item){explode($item,$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$item){explode(',',$text,$item);}}`,
		`<?php function f(string $text,$items){foreach($items as$item){str_split($text,0);}}`,
		`<?php function f(string $text,$items){foreach($items as$item){str_split($text,-1);}}`,
		`<?php function f(string $text){foreach(explode(',',$text)as$part){echo $part;}}`,
		`<?php function f(string $text,$items){foreach($items as$item){explode(',',$text);break;}}`,
		`<?php function f(string $text,$items){global $outside;foreach($items as$item){explode(',',$text);}}`,
		`<?php function f(string $text,$items){extract([]);foreach($items as$item){explode(',',$text);}}`,
		`<?php function split(string $text){return explode(',',$text);}function f(string $text,$items){foreach($items as$item){split($text);}}`,
		`<?php namespace N;function explode($a,$b){}function f(string $text,$items){foreach($items as$item){explode(',',$text);}}`,
	} {
		if got := splitFactsFor(t, source); len(got) != 0 {
			t.Fatal(source, got)
		}
	}
}

func TestInvariantSplitBudget(t *testing.T) {
	source := `<?php function f(string $text,$items){foreach($items as$item){` + strings.Repeat(`explode(',',$text);`, 2500) + `}}`
	f := scanParse("budget-split.php", source)
	s := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	if !strings.Contains(strings.Join(s.Unknown(f), ";"), "invariant string analysis budget") {
		t.Fatal(s.Unknown(f))
	}
	for _, fact := range s.Facts(f) {
		if fact.Kind == LoopInvariantStringSplit {
			t.Fatal("partial facts", fact)
		}
	}
}

func BenchmarkInvariantStringSplit(b *testing.B) {
	f := scanParse("split.php", `<?php function f(string $text,array $items){foreach($items as$item){count(explode(',',$text));}}`)
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	}
}

func TestSplitProofBoundaries(t *testing.T) {
	for _, expr := range []string{`+2`, `-2`, `!2`, `2.5`, `99999999999999999999999999999`} {
		_, _, e := scanRegressionModel(t, `<?php function probe(){return `+expr+`;}`)
		_, got := splitInt(e)
		if want := expr == "+2" || expr == "-2"; got != want {
			t.Fatal(expr, got)
		}
	}
	for _, body := range []string{`$x='a';$x='b';return $x;`, `if(true){$x='a';}return $x;`, `$x.='a';return $x;`, `$x=&$y;return $x;`, `return $x;$x='a';`} {
		_, c, e := scanRegressionModel(t, `<?php function probe(){`+body+`}`)
		s := (&scanModel{}).stringLoopSummary(c)
		if splitDefinition(s, "$x", e) != nil {
			t.Fatal("ambiguous definition", body)
		}
		s.remaining = 0
		if splitDefinition(s, "$x", e) != nil {
			t.Fatal("ambiguous definition", body)
		}
	}
	for _, expr := range []string{`$v`, `$this`, `$_GET`, `$$v`, `1`, `$v[0]`} {
		m, c, e := scanRegressionModel(t, `<?php function probe($v){return `+expr+`;}`)
		s := m.stringLoopSummary(c)
		if m.splitNativeString(s, nil, e, map[string]bool{}) {
			t.Fatal("nil string")
		}
		if m.splitNativeString(s, e, e, map[string]bool{"$v": true}) {
			t.Fatal("unproven string", expr)
		}
		s.remaining = 0
		if m.splitNativeString(s, e, e, map[string]bool{}) {
			t.Fatal("unproven budget string", expr)
		}
	}
	for i, source := range []string{
		`<?php function f($items){$text='a';foreach($items as$v){explode(',',$text);continue;}}`,
		`<?php function f($items){$text='a';foreach($items as$v){continue;explode(',',$text);}}`,
		`<?php function f($items){$text='a';$text='b';foreach($items as$v){explode(',',$text);}}`,
	} {
		want := 0
		if i == 0 {
			want = 1
		}
		if got := splitFactsFor(t, source); len(got) != want {
			t.Fatal(source, got)
		}
	}
	m, c, e := scanRegressionModel(t, `<?php function probe(string $v){return $v;}`)
	s := m.stringLoopSummary(c)
	loop := c.body
	s.complete = false
	if m.invariantString(s, loop, e, e) {
		t.Fatal("unproven invariant")
	}
	s.complete = true
	s.blocked = true
	if m.invariantString(s, loop, e, e) {
		t.Fatal("unproven invariant")
	}
	s.blocked = false
	s.remaining = 0
	if m.invariantString(s, loop, e, e) {
		t.Fatal("unproven invariant")
	}
}

func TestSplitInvariantMemoAndOpaqueBudget(t *testing.T) {
	m, c, e := scanRegressionModel(t, `<?php function probe(string $v){return $v;}`)
	for _, budget := range []int{0, 100} {
		s := m.stringLoopSummary(c)
		s.opaque = []syntax.Node{e}
		s.remaining = budget
		s.types[stringProofKey{root: "$v", at: e}] = true
		if m.invariantString(s, c.body, e, e) {
			t.Fatal("opaque operation")
		}
	}
	s := m.stringLoopSummary(c)
	s.opaque = []syntax.Node{c.node}
	for range 2 {
		if !m.invariantString(s, c.body, e, e) {
			t.Fatal("stable memo")
		}
	}
	s = m.stringLoopSummary(c)
	s.definitions["$v"] = []*syntax.Assign{{}}
	s.remaining = 0
	m.splitNativeString(s, e, e, map[string]bool{})
}

func TestSplitReachability(t *testing.T) {
	for _, tt := range []struct {
		body string
		want int
	}{
		{`explode(',', $text);continue;`, 1},
		{`continue;explode(',', $text);`, 0},
		{`return;explode(',', $text);`, 0},
		{`try{explode(',', $text);return;}finally{}`, 0},
	} {
		if got := splitFactsFor(t, `<?php function f(string $text,$items){foreach($items as$v){`+tt.body+`}}`); len(got) != tt.want {
			t.Fatal(tt, got)
		}
	}
}
