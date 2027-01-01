package infer_test

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/names"
	"github.com/janalis/custos/internal/semantic/types"
)

func TestExitCallableInference(t *testing.T) {
	for _, expression := range []string{`exit(...)`, `die(...)`, `exit`, `die()`, `exit(status: 1)`, `(exit(...))(1)`, `(die(...))('done')`} {
		t.Run(expression, func(t *testing.T) {
			f := syntax.Parse("exit.php", []byte("<?php "+expression+";"), syntax.Options{Version: phpversion.PHP84})
			if len(f.Errors) != 0 {
				t.Fatal(f.Errors)
			}
			env := infer.NewEnv(f, names.New(f), index.New(nil), phpversion.PHP84, infer.Options{})
			got := env.TypeOf(f.Stmts[0].(*syntax.ExprStmt).Expr)
			want := "never"
			if expression == `exit(...)` || expression == `die(...)` {
				want = `\Closure`
				if ret := types.CallableReturn(got).String(); ret != "never" {
					t.Errorf("callable return = %s", ret)
				}
			}
			if got.String() != want {
				t.Errorf("got %s, want %s", got, want)
			}
			if native := env.Native().TypeOf(f.Stmts[0].(*syntax.ExprStmt).Expr); native.DocString() != got.DocString() {
				t.Errorf("native type = %s, want %s", native.DocString(), got.DocString())
			}
		})
	}
	checkVer(t, phpversion.PHP84, false, `<?php function f(?string $s) {
 if ($s === null) { exit(...); }
 t('nullable', $s);
 $x = 1;
 exit(...);
 t('reachable', $x);
}`, map[string]string{"nullable": "null|string", "reachable": "int<1, 1>"})
}

func TestImmediateExitInvocationFlow(t *testing.T) {
	checkVer(t, phpversion.PHP84, false, `<?php
function guard(?string $s) {
 if ($s === null) { ((exit(...))(1)); }
 t('narrowed', $s);
}
function callableGuard(?string $s) {
 if ($s === null) { (exit(...))(...); }
 t('nullable', $s);
}
function exitGenerator() { yield 1; ((exit(...))(1)); }
function dieGenerator() { yield 1; (die(...))('done'); }
function callableGenerator() { yield 1; (exit(...))(...); }
t('exitCompletion', exitGenerator()->getReturn());
t('dieCompletion', dieGenerator()->getReturn());
t('callableCompletion', callableGenerator()->getReturn());
`, map[string]string{"narrowed": "string", "nullable": "null|string", "exitCompletion": "never", "dieCompletion": "never", "callableCompletion": "null"})
}

// A guard whose every path ends in a call that never returns narrows what
// follows it, whatever statement holds the calls.
func TestNeverCallGuards(t *testing.T) {
	checkVer(t, phpversion.PHP84, false, `<?php
function stop(): never { exit; }
function tried(?string $s) {
 if ($s === null) { try { stop(); } catch (Exception $e) { stop(); } }
 t('tried', $s);
}
function cleaned(?string $s) {
 if ($s === null) { try { echo 1; } finally { stop(); } }
 t('cleaned', $s);
}
function switched(?string $s, $a) {
 if ($s === null) { switch ($a) { case 1: stop(); default: stop(); } }
 t('switched', $s);
}
function looped(?string $s, $a) {
 if ($s === null) { do { stop(); } while ($a); }
 t('looped', $s);
}
function swallowed(?string $s) {
 if ($s === null) { try { stop(); } catch (Exception $e) { echo 1; } }
 t('swallowed', $s);
}
`, map[string]string{"tried": "string", "cleaned": "string", "switched": "string", "looped": "string", "swallowed": "null|string"})
}

func TestExitAssignmentFlow(t *testing.T) {
	checkVer(t, phpversion.PHP84, false, `<?php
function exiting($flag) {
 if ($flag) { $value = 'assigned'; } else { ((exit(...))(1)); }
 t('assigned', $value);
}
function creating($flag) {
 if ($flag) { $value = 'assigned'; } else { (exit(...))(...); }
 t('possiblyUndefined', $value);
}
`, map[string]string{"assigned": "string<len 8, 8>", "possiblyUndefined": "null|string<len 8, 8>"})
}

func BenchmarkExitInference(b *testing.B) {
	for _, expression := range []string{`exit()`, `exit(...)`} {
		b.Run(expression, func(b *testing.B) {
			f := syntax.Parse("exit.php", []byte("<?php "+expression+";"), syntax.Options{Version: phpversion.PHP84})
			ix, resolver := index.New(nil), names.New(f)
			expr := f.Stmts[0].(*syntax.ExprStmt).Expr
			b.ReportAllocs()
			for b.Loop() {
				infer.NewEnv(f, resolver, ix, phpversion.PHP84, infer.Options{}).TypeOf(expr)
			}
		})
	}
}
