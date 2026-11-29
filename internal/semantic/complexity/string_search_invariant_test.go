package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func invariantSearchFacts(t testing.TB, source string, php phpversion.Version) []ScanFact {
	t.Helper()
	f := scanParse("search.php", source)
	if len(f.Errors) > 0 {
		t.Fatal(f.Errors)
	}
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, php).Facts(f) {
		if fact.Kind == LoopInvariantStringSearch {
			out = append(out, fact)
		}
	}
	return out
}

func TestInvariantSearchSites(t *testing.T) {
	for _, tt := range []struct {
		body string
		want int
	}{
		{`strpos($text,'a');`, 1},
		{`substr_count($text,'a');`, 1},
		{`str_contains($text,'a');`, 1},
		{`$needle='a';foreach($items as$v){strpos($text,$needle);} return;`, 1},
		{`strpos($text,'');`, 0},
		{`if($needle!==''){$needle='';strpos($text,$needle);}`, 0},
		{`strpos($text,$v);`, 0},
		{`strpos($text,'a',0);`, 0},
		{`$text.='a';strpos($text,'a');`, 0},
		{`unknown();strpos($text,'a');`, 0},
		{`continue;strpos($text,'a');`, 0},
		{`strpos($text,'a');continue;`, 1},
		{`try{strpos($text,'a');return;}finally{}`, 0},
		{`strpos(haystack:$text,needle:'a');`, 0},
		{`strpos(...[$text,'a']);`, 0},
	} {
		source := `<?php function f(string $text,array $items){foreach($items as$v){` + tt.body + `}}`
		if got := invariantSearchFacts(t, source, phpversion.PHP84); len(got) != tt.want {
			t.Fatal(tt, got)
		}
	}
	for _, source := range []string{
		`<?php function f(string $text,string $needle,array $items){if($needle!==''){foreach($items as$v){strpos($text,$needle);}}}`,
		`<?php function f(string $text,array $items){$needle='a';foreach($items as$v){strpos($text,$needle);}}`,
		`<?php function f(string $text,array $items){$n='a';$needle=$n;foreach($items as$v){strpos($text,$needle);}}`,
		`<?php class C{function f(string $text,array $items){foreach($items as$v){strpos($text,'a');}}}`,
		`<?php $f=function(string $text,array $items){foreach($items as$v){strpos($text,'a');}};`,
		`<?php function f(array $items){foreach($items as$v){strpos('aaa','a');}}`,
	} {
		if got := invariantSearchFacts(t, source, phpversion.PHP84); len(got) != 1 {
			t.Fatal(source, got)
		}
	}
}

func TestInvariantSearchNonemptyAndVersion(t *testing.T) {
	for _, tt := range []struct{ setup, needle string }{
		{``, `$needle`},
		{`$needle='';`, `$needle`},
		{`$needle='a';$needle='b';`, `$needle`},
		{``, `1`},
		{``, `$needle[0]`},
		{`$needle='a';`, `$needle`},
	} {
		m, c, e := scanRegressionModel(t, `<?php function probe(string $text,$needle){`+tt.setup+`return `+tt.needle+`;}`)
		s := m.stringLoopSummary(c)
		got := invariantNonempty(s, e, e, map[string]bool{})
		if got != (tt.setup == `$needle='a';`) {
			t.Fatal(tt, got)
		}
		if invariantNonempty(s, e, e, map[string]bool{"$needle": true}) {
			t.Fatal("cycle", tt)
		}
		s.remaining = 0
		if invariantNonempty(s, e, e, map[string]bool{}) {
			t.Fatal("budget", tt)
		}
	}
	source := `<?php function f(string $text,array $items){foreach($items as$v){str_contains($text,'a');}}`
	if got := invariantSearchFacts(t, source, phpversion.PHP74); len(got) != 0 {
		t.Fatal(got)
	}
	if got := invariantSearchFacts(t, source, phpversion.PHP80); len(got) != 1 {
		t.Fatal(got)
	}
	source = `<?php namespace N;function strpos($a,$b){}function f(string $text,array $items){foreach($items as$v){strpos($text,'a');}}`
	if got := invariantSearchFacts(t, source, phpversion.PHP84); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestInvariantSearchBudget(t *testing.T) {
	f := scanParse("many-search.php", `<?php function f(string $text,array $items){foreach($items as$v){`+strings.Repeat(`strpos($text,'a');`, 2500)+`}}`)
	s := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	if !strings.Contains(strings.Join(s.Unknown(f), ";"), "invariant string analysis budget") {
		t.Fatal(s.Unknown(f))
	}
	for _, fact := range s.Facts(f) {
		if fact.Kind == LoopInvariantStringSearch {
			t.Fatal("partial", fact)
		}
	}
}

func BenchmarkInvariantStringSearch(b *testing.B) {
	f := scanParse("search.php", `<?php function f(string $text,array $items){foreach($items as$v){strpos($text,'a');}}`)
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	}
}

func TestInvariantNonemptyGuardBudgets(t *testing.T) {
	m, c, _ := scanRegressionModel(t, `<?php function probe(string $needle){$other=1;if($needle!==''){return $needle;}}`)
	var value syntax.Expr
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if ret, ok := n.(*syntax.Return); ok {
			value = ret.Expr
		}
		return true
	})
	for _, budget := range []int{1, 4} {
		s := m.stringLoopSummary(c)
		s.remaining = budget
		if invariantNonempty(s, value, value, map[string]bool{}) {
			t.Fatal("incomplete guard proof", budget)
		}
		if s.complete {
			t.Fatal("expected budget exhaustion", budget)
		}
	}
}
