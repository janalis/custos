package complexity

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// Analyze estimates each declared callable for the latest supported PHP
// version, as the tests read it.
func Analyze(files []*syntax.File) []Result {
	return AnalyzeSnapshot(files, BuildScanSnapshot(files, nil, phpversion.Max))
}

func TestEstimates(t *testing.T) {
	cases := []struct {
		src, time string
		unknown   bool
	}{
		{`function f(array $a) { return 1; }`, "O(1)", false},
		{`function f(array $a) { foreach ($a as $v) { echo $v; } }`, "O(n1)", false},
		{`function f(array $a,array $b) { foreach ($a as $v) { foreach ($b as $w) { echo $w; } } }`, "n1*n2", false},
		{`function f(array $a) { foreach ($a as $v) { foreach ($a as $w) { echo $w; } } }`, "n1^2", false},
		{`function f(array $a) { while (true) {} }`, "unknown", true},
		{`function f(array $a) { mystery($a); }`, "unknown", true},
		{`function f(array $a) { in_array(1,$a,true); }`, "O(n1)", false},
		{`function f(array $a) { foreach (load() as $v) {} }`, "unknown", true},
	}
	for _, tt := range cases {
		t.Run(tt.src, func(t *testing.T) {
			f := syntax.Parse("input.php", []byte("<?php "+tt.src), syntax.Options{})
			if len(f.Errors) > 0 {
				t.Fatal(f.Errors)
			}
			got := Analyze([]*syntax.File{f})
			if len(got) != 1 {
				t.Fatal(got)
			}
			if !strings.Contains(got[0].Time, tt.time) {
				t.Fatalf("got %s want %s", got[0].Time, tt.time)
			}
			if strings.HasPrefix(got[0].Time, "unknown") != tt.unknown {
				t.Fatal(got[0])
			}
		})
	}
}

func TestInventory(t *testing.T) {
	f := syntax.Parse("input.php", []byte(`<?php interface I { function f(); } function f() { $c=function(array $a) { return count($a); }; $d=fn(array $a)=>strlen($a); }`), syntax.Options{})
	got := Analyze([]*syntax.File{f})
	if len(got) != 4 {
		t.Fatal(got)
	}
	if got[0].Time == "O(1)" {
		t.Fatal("abstract body must be unknown")
	}
}

func BenchmarkAnalyze(b *testing.B) {
	f := syntax.Parse("bench.php", []byte(`<?php function f(array $a,array $b) { foreach ($a as $v) { foreach ($b as $w) { echo $v,$w; } } }`), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		Analyze([]*syntax.File{f})
	}
}

func TestProjectComposition(t *testing.T) {
	files := []*syntax.File{
		syntax.Parse("a.php", []byte(`<?php function work(array $items) { foreach ($items as $x) {} }`), syntax.Options{}),
		syntax.Parse("b.php", []byte(`<?php function caller(array $a,array $b) { foreach ($a as $x) { work($b); } }`), syntax.Options{}),
	}
	got := Analyze(files)
	if len(got) != 2 || !strings.Contains(got[1].Time, "n1*n2") || strings.HasPrefix(got[1].Time, "unknown") {
		t.Fatal(got)
	}
}

func TestRecursiveCosts(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{`function recur(int $n) { if ($n <= 1) return 0; return recur($n-1); }`, "O(n1)"},
		{`function recur(int $n) { return recur($n); }`, "unknown"},
		{`function recur(int $n) { if ($n <= 1) return 0; return recur($n+1); }`, "unknown"},
	} {
		f := syntax.Parse("r.php", []byte("<?php "+tt.src), syntax.Options{})
		got := Analyze([]*syntax.File{f})
		if len(got) != 1 || !strings.HasPrefix(got[0].Time, tt.want) {
			t.Fatal(got)
		}
	}
}

func TestCountedLoop(t *testing.T) {
	f := syntax.Parse("f.php", []byte(`<?php function f(array $a) { for ($i=0;$i<\count($a);$i++) {} }`), syntax.Options{})
	got := Analyze([]*syntax.File{f})
	if len(got) != 1 || got[0].Time != "O(n1)" {
		t.Fatal(got)
	}
}

func TestRecurrenceFamilies(t *testing.T) {
	for _, tt := range []struct{ body, time, space string }{
		{`return f(\intdiv($n,2));`, "O(log(n1))", "O(log(n1))"},
		{`return f(\intdiv($n,2))+f(\intdiv($n,2));`, "O(n1)", "O(log(n1))"},
		{`return f($n-1)+f($n-1);`, "O(2^n1)", "O(n1)"},
	} {
		f := syntax.Parse("r.php", []byte(`<?php function f(int $n) { if ($n<=1) return 0; `+tt.body+` }`), syntax.Options{})
		got := Analyze([]*syntax.File{f})
		if len(got) != 1 || got[0].Time != tt.time || got[0].Space != tt.space {
			t.Fatalf("%s: %+v", tt.body, got)
		}
	}
}

func TestConservativeOperations(t *testing.T) {
	cases := []string{
		`function f($a){foreach($a as &$v){} }`,
		`function f(array $a){$a=[]; $a[0]=1; $b=&$a; $b.=1; return $a[0];}`,
		`function f(){for(;;){} }`,
		`function f(){eval('');include 'a'; $b=new C; $b->f(); C::f(); $b->p;yield 1;}`,
		`function f(){return 'a'.'b';}`,
		`function f($a){$a();}`,
		`function f(){count();count(...$a);in_array(1);array_merge();}`,
		`function f(array $a){$b=array_values($a);return array_keys($a);}`,
		`function f(array $a){foreach($a as $x){} } function g(array $a){f();f(a:$a);}`,
		`function f(){} function f(){} function g(){f();}`,
		`namespace A; function f(){count([]);}`,
		`class C {function f(){return 0;}}`,
		`if (true) { function f(){return 0;} }`,
		`function f(array $a){return [];}`,
		`function f(array $a){` + strings.Repeat(`count($a);`, 140) + `}`,
		`function f(int $n){if($n<=1)return 0;return f(\intdiv($n,2));} function g(array $a){f($a);}`,
	}
	for _, src := range cases {
		f := syntax.Parse("cases.php", []byte("<?php "+src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("%s: %v", src, f.Errors)
		}
		if len(Analyze([]*syntax.File{f})) == 0 {
			t.Fatal(src)
		}
	}
}

func TestIndependentCosts(t *testing.T) {
	if got := join([]cost{{"n": 1}, {"m": 1}}); got != "O(m + n)" {
		t.Fatal(got)
	}
	if got := join([]cost{{"n": 1}, {"n": 2}}); got != "O(n^2)" {
		t.Fatal(got)
	}
}

func TestStaticMethodComposition(t *testing.T) {
	f := syntax.Parse("method.php", []byte(`<?php class C { static function each(array $a){foreach($a as $v){}} } function f(array $a,array $b){foreach($a as $v){ C::each($b); }}`), syntax.Options{})
	got := Analyze([]*syntax.File{f})
	if len(got) != 2 || got[1].Time != "O(n1*n2)" {
		t.Fatal(got)
	}
}

func TestMultiplicativeLoop(t *testing.T) {
	f := syntax.Parse("log.php", []byte(`<?php function f(int $n){for($i=1;$i<$n;$i*=2){}}`), syntax.Options{})
	got := Analyze([]*syntax.File{f})
	if len(got) != 1 || got[0].Time != "O(log(n1))" {
		t.Fatal(got)
	}
}

func TestMultiplicativeLoopRejections(t *testing.T) {
	for _, src := range []string{
		`for($i=0;$i<$n;$i*=2){}`, `for(++$i;$i<$n;$i*=2){}`, `for($a[0]=1;$i<$n;$i*=2){}`, `for($i=1;true;$i*=2){}`, `for($i=1;1<$n;$i*=2){}`, `for($i=1;$i<1;$i*=2){}`, `for($i=1;$i<$n;$i*=3){}`, `for($i=1;$i<$n;$j*=2){}`, `for($i=1;$i<$n;$i*=2){$i=1;}`, `for($i=1;$i<$n;$i++){}`,
	} {
		f := syntax.Parse("reject.php", []byte(`<?php function f(int $n){`+src+`}`), syntax.Options{})
		fn := f.Stmts[0].(*syntax.Function)
		loop := fn.Body.Stmts[0].(*syntax.For)
		if _, ok := multiplicativeLoop(loop); ok {
			t.Fatal(src)
		}
	}
}

func TestNonGlobalMethods(t *testing.T) {
	for _, src := range []string{`$a=new class {static function f(){}};`, `namespace A; class C{static function f(){}}`} {
		f := syntax.Parse("method.php", []byte("<?php "+src), syntax.Options{})
		if len(Analyze([]*syntax.File{f})) != 1 {
			t.Fatal(src)
		}
	}
}

func TestMergeDimensions(t *testing.T) {
	f := syntax.Parse("merge.php", []byte(`<?php function f(array $a,array $b){$c=array_merge($a,$b);return array_merge($a,$b);} function g(array $a){return array_merge(...$a);}`), syntax.Options{})
	got := Analyze([]*syntax.File{f})
	if got[0].Time != "O(n1 + n2)" || got[0].Space != "O(n1 + n2)" || !strings.HasPrefix(got[1].Time, "unknown") {
		t.Fatal(got)
	}
}

func TestQualifiedMembershipAndNamedArguments(t *testing.T) {
	for _, tt := range []struct{ body, want string }{
		{`\in_array(1,$a,true);`, "O(n1)"},
		{`\array_search(1,$a,true);`, "O(n1)"},
		{`\in_array(haystack:$a,needle:1,strict:true);`, "unknown"},
		{`\array_search(needle:1,haystack:$a);`, "unknown"},
		{`\count(value:$a);`, "unknown"},
		{`\array_reverse(array:$a);`, "unknown"},
	} {
		f := syntax.Parse("qualified.php", []byte(`<?php function f(array $a){`+tt.body+`}`), syntax.Options{})
		got := Analyze([]*syntax.File{f})
		if !strings.HasPrefix(got[0].Time, tt.want) {
			t.Fatalf("%s: %+v", tt.body, got)
		}
	}
}

func TestDimensionTenSubstitution(t *testing.T) {
	params := []string{}
	args := []string{}
	for i := 1; i <= 10; i++ {
		params = append(params, "array $p"+fmt.Sprint(i))
		args = append(args, "$a")
	}
	args[9] = "$b"
	src := `<?php function ten(` + strings.Join(params, ",") + `){foreach($p10 as $v){}} function caller(array $a,array $b){ten(` + strings.Join(args, ",") + `);}`
	f := syntax.Parse("ten.php", []byte(src), syntax.Options{})
	got := Analyze([]*syntax.File{f})
	if got[1].Time != "O(n2)" {
		t.Fatal(got)
	}
}

func TestDimensionMeanings(t *testing.T) {
	f := syntax.Parse("meanings.php", []byte(`<?php function f(int $n,string $s,array $a,$unknown){for($i=1;$i<$n;$i*=2){}}`), syntax.Options{})
	got := Analyze([]*syntax.File{f})[0]
	want := []string{"numeric magnitude", "byte length", "cardinality", "unresolved"}
	for i, w := range want {
		if !strings.Contains(got.Dimensions[i].Meaning, w) {
			t.Fatal(got)
		}
	}
}
