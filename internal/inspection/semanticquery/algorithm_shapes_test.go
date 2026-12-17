package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

type callableProbe struct {
	check func(*analysis.Context, syntax.Node)
}

func (callableProbe) ID() string { return "LoopInvariantArrayKeys" }
func (callableProbe) Semantic()  {}
func (callableProbe) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}
func (r callableProbe) Check(ctx *analysis.Context, n syntax.Node) { r.check(ctx, n) }

func probeCallables(t *testing.T, php phpversion.Version, src string, check func(*analysis.Context, syntax.Node)) {
	t.Helper()
	r := callableProbe{check}
	e, err := analysis.NewEngine([]analysis.Rule{r}, analysis.Config{Only: []string{r.ID()}, PHP: php})
	if err != nil {
		t.Fatal(err)
	}
	f := syntax.ParseBest("shapes.php", []byte(src), syntax.Options{Version: php})
	if len(f.Errors) != 0 {
		t.Fatal(f.Errors)
	}
	e.Analyze(f)
}

func TestWrittenConst(t *testing.T) {
	f := syntax.Parse("c.php", []byte(`<?php f(TRUE, true, \true, false, 'true', $true);`), syntax.Options{})
	ctx := analysis.NewTestContext(mustEngine(t), f)
	var got []bool
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if call, ok := n.(*syntax.FuncCall); ok {
			for _, a := range call.Args.Args {
				got = append(got, WrittenConst(ctx, a.(*syntax.Arg).Value, "true"))
			}
		}
		return true
	})
	want := []bool{true, true, false, false, false, false}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func mustEngine(t *testing.T) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine(nil, analysis.Config{EnableAll: true})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestArrayInputCallable(t *testing.T) {
	src := `<?php
function ok(array $a) { 1; 2; 3; 4; }
function &byRef(array $a) { 1; 2; 3; 4; }
function three(array $a) { 1; 2; 3; }
function two(array $a, $b) { 1; 2; 3; 4; }
function untyped($a) { 1; 2; 3; 4; }
function typed(iterable $a) { 1; 2; 3; 4; }
function refParam(array &$a) { 1; 2; 3; 4; }
function variadic(array ...$a) { 1; 2; 3; 4; }
function defaulted(array $a = []) { 1; 2; 3; 4; }
class C {
	function method(ARRAY $a) { 1; 2; 3; 4; }
	function &refMethod(array $a) { 1; 2; 3; 4; }
}
$ok = function (array $a) use ($x) { 1; 2; 3; 4; };
$ref = function &(array $a) { 1; 2; 3; 4; };
$capture = function (array $a) use (&$x) { 1; 2; 3; 4; };
`
	want := map[string]bool{"ok": true, "method": true, "closure 0": true}
	var got []string
	closures := 0
	probeCallables(t, phpversion.PHP80, src, func(ctx *analysis.Context, n syntax.Node) {
		body, p := ArrayInputCallable(ctx, n, 4)
		if (body == nil) != (p == nil) {
			t.Fatal("body and parameter come together")
		}
		name := ""
		switch fn := n.(type) {
		case *syntax.Function:
			name = fn.Name.Value
		case *syntax.Method:
			name = fn.Name.Value
		case *syntax.Closure:
			name = "closure " + string(rune('0'+closures))
			closures++
		}
		if (body != nil) != want[name] {
			t.Errorf("%s: got %v", name, body != nil)
		}
		got = append(got, name)
	})
	if len(got) != 14 {
		t.Fatalf("visited %v", got)
	}
	probeCallables(t, phpversion.PHP74, `<?php function ok(array $a) { 1; 2; 3; 4; }`, func(ctx *analysis.Context, n syntax.Node) {
		if body, _ := ArrayInputCallable(ctx, n, 4); body != nil {
			t.Error("PHP 7.4 is too old")
		}
	})
	ctx := analysis.NewTestContext(mustEngine(t), syntax.Parse("e.php", []byte(`<?php echo 1;`), syntax.Options{}))
	if body, _ := ArrayInputCallable(ctx, ctx.File.Stmts[0], 1); body != nil {
		t.Error("a statement is no callable")
	}
}

func TestRewritableRoles(t *testing.T) {
	cases := map[string]bool{
		`function f(array $a) { for ($i = 0; $i < 3; $i++) { $s = $a[$i]; } }`:                   true,
		`function f(array $a) { for ($i = 0; $i < 3; $i++) { $s = $a[$i]; /* keep */ } }`:        false,
		`function f(array $a) { for ($i = 0; $i < 3; $i++) { $a[$i] = 1; } }`:                    false,
		`$f = function (array $a) use ($x) { for ($i = 0; $i < 3; $i++) { $s = $a[$i]; } };`:     true,
		`$f = function (array $a) use ($s, $y) { for ($i = 0; $i < 3; $i++) { $s = $a[$i]; } };`: false,
	}
	for body, want := range cases {
		probeCallables(t, phpversion.PHP80, "<?php "+body, func(ctx *analysis.Context, n syntax.Node) {
			fnBody := syntax.FuncLikeBody(n)
			loop := fnBody.Stmts[0].(*syntax.For)
			p := syntax.FuncLikeParams(n)[0]
			if got := RewritableRoles(ctx, n, fnBody, loop, p, []string{"a", "i", "s"}); got != want {
				t.Errorf("%s: got %v", body, got)
			}
			for _, roles := range [][]string{{"a", "i", "a"}, {"a", "this"}, {"a", ""}, {"a", "_GET"}} {
				if RewritableRoles(ctx, n, fnBody, loop, p, roles) {
					t.Errorf("%s: roles %v accepted", body, roles)
				}
			}
		})
	}
}
