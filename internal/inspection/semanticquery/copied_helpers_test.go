package semanticquery

import (
	"maps"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// probeArg runs check on the first argument of each `probe(...)` call.
func probeArg(t *testing.T, src string, check func(*analysis.Context, *syntax.FuncCall, syntax.Expr)) {
	t.Helper()
	ran := false
	probeNative(t, src, func(ctx *analysis.Context, c *syntax.FuncCall) {
		ran = true
		check(ctx, c, CallArgument(c.Args, 0, "value"))
	})
	if !ran {
		t.Fatalf("%s: no probe", src)
	}
}

func TestNativeByteLength(t *testing.T) {
	for _, tc := range []struct {
		src   string
		want  int64
		known bool
	}{
		{`probe('abc');`, 3, true},
		{`$k = 'abcd'; probe($k);`, 4, true},
		{`probe(random_bytes(16));`, 16, true},
		{`probe(random_bytes(0));`, 0, false},
		{`probe(random_bytes($n));`, 0, false},
		{`probe(str_repeat('ab', 3));`, 6, true},
		{`probe(str_repeat('ab', -1));`, 0, false},
		{`probe(str_repeat('ab', 2000000));`, 0, false},
		{`probe(str_repeat($s, 3));`, 0, false},
		{`probe(strtoupper('ab'));`, 0, false},
		{`probe($s);`, 0, false},
	} {
		probeArg(t, tc.src, func(ctx *analysis.Context, _ *syntax.FuncCall, arg syntax.Expr) {
			got, known := NativeByteLength(ctx, arg)
			if known != tc.known || known && got != tc.want {
				t.Errorf("%s: got %d %v", tc.src, got, known)
			}
		})
	}
}

func TestNativeNumber(t *testing.T) {
	for _, tc := range []struct {
		src   string
		want  float64
		known bool
	}{
		{`probe(2);`, 2, true},
		{`probe(1.5);`, 1.5, true},
		{`probe(-1_000.5);`, -1000.5, true},
		{`probe(+(2.5));`, 2.5, true},
		{`$x = -0.5; probe($x);`, -0.5, true},
		{`probe(!1.5);`, 0, false},
		{`probe('1.5');`, 0, false},
		{`probe($x);`, 0, false},
	} {
		probeArg(t, tc.src, func(ctx *analysis.Context, _ *syntax.FuncCall, arg syntax.Expr) {
			got, known := NativeNumber(ctx, arg)
			if known != tc.known || known && got != tc.want {
				t.Errorf("%s: got %v %v", tc.src, got, known)
			}
		})
	}
}

func TestParseStrPairs(t *testing.T) {
	got, ok := ParseStrPairs("a.b=1&c+d=%41&e=")
	if want := map[string]string{"a_b": "1", "c_d": "A", "e": ""}; !ok || !maps.Equal(got, want) {
		t.Fatalf("got %v %v", got, ok)
	}
	for _, text := range []string{"a", "a=1&a=2", "a.b=1&a_b=2", "a[]=1", "%zz=1", "a=%zz", " a=1", "a%00=1"} {
		if _, ok := ParseStrPairs(text); ok {
			t.Errorf("%q: parsed", text)
		}
	}
}

func TestPriorRegexMatch(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{`preg_match('/(a)/', $s, $m); probe($m);`, true},
		{`preg_match_all('/(a)/', $s, $m); probe($m);`, false},
		{`preg_match('/(a)/', $s, $other); probe($m);`, false},
		{`preg_match('/(a)/', $s); probe($m);`, false},
		{`$x = preg_match('/(a)/', $s, $m); probe($m);`, false},
		{`probe($m);`, false},
	} {
		probeArg(t, tc.src, func(ctx *analysis.Context, c *syntax.FuncCall, arg syntax.Expr) {
			if got := PriorRegexMatch(ctx, c, arg.(*syntax.Variable), "preg_match") != nil; got != tc.want {
				t.Errorf("%s: got %v", tc.src, got)
			}
		})
	}
}

func TestRequestKey(t *testing.T) {
	for _, tc := range []struct {
		src, want string
		known     bool
	}{
		{`function f() { probe($_GET['id']); }`, "id", true},
		{`function f() { $v = $_COOKIE['s']; probe($v); }`, "s", true},
		{`function f() { probe($_ENV['id']); }`, "", false},
		{`function f() { probe($_GET[$k]); }`, "", false},
		{`function f() { $_POST['id'] = 1; probe($_POST['id']); }`, "", false},
		{`function f() { probe($a['id']); }`, "", false},
		{`function f() { probe($a->b['id']); }`, "", false},
		{`function f() { probe('id'); }`, "", false},
	} {
		probeArg(t, tc.src, func(ctx *analysis.Context, _ *syntax.FuncCall, arg syntax.Expr) {
			got, known := RequestKey(ctx, arg)
			if got != tc.want || known != tc.known {
				t.Errorf("%s: got %q %v", tc.src, got, known)
			}
		})
	}
}

func TestArgAtBindsByRef(t *testing.T) {
	for _, tc := range []struct {
		src  string
		at   int
		want bool
	}{
		{`probe(preg_match('/a/', $s, $m));`, 2, true},
		{`probe(preg_match('/a/', $s, $m));`, 0, false},
		{`probe(preg_match('/a/', subject: $s, matches: $m));`, 2, true},
		{`probe(preg_match('/a/', subject: $s, matches: $m));`, 1, false},
		{`probe(sscanf($s, '%d %d', $a, $b));`, 3, true},
		{`probe(strlen($s, $t));`, 1, false},
		{`probe(unknown_function($s));`, 0, false},
	} {
		probeArg(t, tc.src, func(ctx *analysis.Context, _ *syntax.FuncCall, arg syntax.Expr) {
			if got := ArgAtBindsByRef(ctx, arg.(*syntax.FuncCall).Args, tc.at); got != tc.want {
				t.Errorf("%s at %d: got %v", tc.src, tc.at, got)
			}
		})
	}
}

func TestFiberStartedBefore(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{`function f() { $f = new Fiber(fn() => 1); $f->start(); probe($f->resume()); }`, true},
		{`function f() { $f = new Fiber(fn() => 1); probe($f->resume()); }`, false},
		{`function f() { $f = new Fiber(fn() => 1); $g = new Fiber(fn() => 1); $g->start(); probe($f->resume()); }`, false},
	} {
		probeArg(t, tc.src, func(ctx *analysis.Context, _ *syntax.FuncCall, arg syntax.Expr) {
			if got := FiberStartedBefore(ctx, arg.(*syntax.MethodCall)); got != tc.want {
				t.Errorf("%s: got %v", tc.src, got)
			}
		})
	}
}
