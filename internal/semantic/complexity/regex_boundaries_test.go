package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/names"
)

func regexTestExpression(src string) (*syntax.File, syntax.Expr) {
	f := syntax.ParseBest("x.php", []byte("<?php $probe="+src+";"), syntax.Options{})
	return f, f.Stmts[0].(*syntax.ExprStmt).Expr.(*syntax.Assign).Value
}

func TestRegexPrivateBoundaries(t *testing.T) {
	f, e := regexTestExpression(`str_ends_with($p,'.*')`)
	m := &scanModel{ix: index.New(nil), php: phpversion.PHP84, calls: map[string][]*scanCallable{}}
	c := &scanCallable{file: f, resolver: names.New(f)}
	logic := regexLogic{model: m, call: c, root: "$p", atoms: map[string]int{}}
	if !regexEval(logic.condition(e), 1) {
		t.Fatal("native suffix atom")
	}
	for i := 0; i < 9; i++ {
		logic.atom(strings.Repeat("x", i+1))
	}
	if !logic.unknown {
		t.Fatal("atom budget")
	}
	for _, src := range []string{`$a&&$b`, `$a+$b`, `$fn()`, `true`, `false`, `!str_ends_with($p,'.*')`} {
		file, expr := regexTestExpression(src)
		l := regexLogic{model: m, call: &scanCallable{file: file, resolver: names.New(file)}, root: "$p", atoms: map[string]int{}}
		l.condition(expr)
	}
	_, unknown := regexTestExpression(`unknown()`)
	logic.emits(unknown)
	regexConsumedDepth(m, c, e, map[string]bool{}, 9)
	regexConsumed(m, c, nil, map[string]bool{})
	if regexUses(nil, "$p") {
		t.Fatal("nil")
	}
	for _, src := range []string{`[$p]`, `['x'=>$p]`, `[$other]`, `[&$p]`, `['x']`} {
		_, expr := regexTestExpression(src)
		regexUses(expr, "$p")
	}
	for _, src := range []string{`$a`, `[...$a]`, `[&$a]`, `['/x/'=>fn()=>0]`} {
		_, expr := regexTestExpression(src)
		regexSinkExprs(expr, true)
	}
	_, call := regexTestExpression(`f($x,$p)`)
	if !regexUsesCallArg(call.(*syntax.FuncCall), "$p") || regexUsesCallArg(call.(*syntax.FuncCall), "$missing") {
		t.Fatal("call arguments")
	}
	file := syntax.ParseBest("abstract.php", []byte(`<?php abstract class B{protected $p;abstract function missing();}class D extends B{} class D extends B{}`), syntax.Options{})
	ix := index.New(nil)
	ix.Add(index.Extract(file))
	model := &scanModel{ix: ix, php: phpversion.PHP84, calls: map[string][]*scanCallable{}}
	cc := &scanCallable{file: file, resolver: names.New(file), class: "B"}
	if regexProperty(model, cc, "$this->absent") != "" {
		t.Fatal("unknown property")
	}
	for _, src := range []string{`$other->missing()`, `$this->$method()`, `$this->absent()`, `$this->missing()`} {
		_, expr := regexTestExpression(src)
		regexVirtualConsumed(model, cc, expr, map[string]bool{})
	}
	var classes strings.Builder
	classes.WriteString("<?php class B{function f(){}} ")
	for i := 0; i < 129; i++ {
		classes.WriteString("class D" + strings.Repeat("x", i) + " extends B{} ")
	}
	large := syntax.ParseBest("classes.php", []byte(classes.String()), syntax.Options{})
	many := index.New(nil)
	many.Add(index.Extract(large))
	_, method := regexTestExpression(`$this->f()`)
	regexVirtualConsumed(&scanModel{ix: many, php: phpversion.PHP84}, &scanCallable{class: "B"}, method, map[string]bool{})
}

func TestRegexGuardAndMutationCases(t *testing.T) {
	for _, src := range []string{strings.Replace(generated, `$p.='.*';`, `if($flag){}elseif(!str_ends_with($p,'.*')){$p.='.*';}`, 1), strings.Replace(generated, `$p.='.*';`, `if($a||$b||$c||$d||$e||$f||$g||$h||$i){$p.='.*';}`, 1)} {
		regexCheck(t, src, GeneratedRegexWildcardOverlap, 0)
	}
	for _, src := range []string{strings.Replace(generated, `$p.='.*';`, `if($escape){$p.='x';}$p.='.*';`, 1), strings.Replace(generated, `$p.='/';`, `$p=substr_replace($p,'?',1,0);`, 1), strings.Replace(generated, `$p.='.*';`, `$p.=$flag ? '.*' : unknown();`, 1)} {
		regexCheck(t, src, GeneratedRegexWildcardOverlap, 1)
	}
	large := "<?php " + strings.Repeat("$x=1;", 12000)
	regexCheck(t, large, RegexRestartBacktracking, 0)
}
