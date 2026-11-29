package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/names"
)

func processingSetup(t *testing.T, src string) (*growthModel, *scanCallable) {
	t.Helper()
	f := syntax.ParseBest("p.php", []byte(src), syntax.Options{})
	if len(f.Errors) > 0 {
		t.Fatal(src, f.Errors)
	}
	ix := index.New(nil)
	ix.Add(index.Extract(f))
	resolver := names.New(f)
	m := &scanModel{ix: ix, php: phpversion.PHP84, calls: map[string][]*scanCallable{}}
	var found *scanCallable
	syntax.Inspect(f, func(n syntax.Node) bool {
		if fn, ok := n.(*syntax.Function); ok {
			key, _ := resolver.Function(fn.Name.Value, fn.Span().Start)
			c := &scanCallable{file: f, node: fn, body: fn.Body, params: fn.Params, resolver: resolver, key: strings.ToLower(key)}
			m.calls[c.key] = append(m.calls[c.key], c)
			if fn.Name.Value == "f" {
				found = c
			}
		}
		return true
	})
	if found == nil {
		t.Fatal("no f")
	}
	return &growthModel{scan: m, budget: 8192, sinks: map[string][]growthSink{}, facts: map[string][]ScanFact{}}, found
}

func processingNeedleCall(c *scanCallable) (syntax.Expr, syntax.Node, syntax.Node) {
	var needle syntax.Expr
	var call syntax.Node
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if f, ok := n.(*syntax.FuncCall); ok {
			if name, ok := f.Name.(*syntax.Name); ok && name.Value == "strpos" {
				args := scanArgs(f.Args)
				if len(args) == 2 {
					needle = args[1]
					call = f
				}
			}
		}
		return true
	})
	return needle, regexLoop(call, c.body), call
}

func TestProcessingNeedleBoundaries(t *testing.T) {
	for _, body := range []string{`$needle++;strpos($s,$needle);`, `unset($needle);strpos($s,$needle);`, `$alias=&$other;strpos($s,$needle);`, `strpos($s,$needle);`} {
		g, c := processingSetup(t, `<?php function f(string $needle){$s='';foreach([1]as$v){`+body+`}}`)
		e, loop, n := processingNeedleCall(c)
		s := growthState{"$needle": {{stringOnly: true, excluded: map[string]bool{}, grown: map[string]syntax.Span{}}}}
		if body == `strpos($s,$needle);` {
			g.budget = 1
		}
		if g.stableConsumerNeedle(c, e, s, loop, n) {
			t.Fatal(body)
		}
	}
	g, c := processingSetup(t, `<?php function f(string $needle){strpos('', $needle);function nested(){}}`)
	e, _, n := processingNeedleCall(c)
	var loop syntax.Node
	s := growthState{"$needle": {{stringOnly: true}}}
	if g.stableConsumerNeedle(c, e, s, nil, n) {
		t.Fatal("unknown empty parameter")
	}
	g.budget = 1
	g.stableConsumerNeedle(c, e, s, nil, n)
	_, unknown := regexTestExpression(`$a[0]`)
	g.budget = 8192
	if g.stableConsumerNeedle(c, unknown, s, nil, n) {
		t.Fatal("nonlocal needle")
	}
	g, c = processingSetup(t, `<?php function f(){if($x){$needle='x';}foreach([1]as$v){strpos('x',$needle);}}`)
	e, loop, n = processingNeedleCall(c)
	g.stableConsumerNeedle(c, e, s, loop, n)
	var definition *syntax.Assign
	syntax.Inspect(c.body, func(node syntax.Node) bool {
		if a, ok := node.(*syntax.Assign); ok && scanRoot(a.Var) == "$needle" {
			definition = a
		}
		return true
	})
	if growthDominates(definition, n, loop) {
		t.Fatal("conditional definition dominates")
	}
	_, c = processingSetup(t, `<?php function f(){foreach([1]as$v){$needle='x';strpos('x',$needle);}}`)
	_, loop, n = processingNeedleCall(c)
	syntax.Inspect(c.body, func(node syntax.Node) bool {
		if a, ok := node.(*syntax.Assign); ok && scanRoot(a.Var) == "$needle" {
			definition = a
		}
		return true
	})
	if growthDominates(definition, n, loop) {
		t.Fatal("per-iteration definition")
	}
	_, expr := regexTestExpression(`$x === ''`)
	if growthExcludesEmpty(expr, "$x") {
		t.Fatal("reversed guard")
	}
}

func TestProcessingFragmentGuards(t *testing.T) {
	for _, body := range []string{`$piece++;$s.=$piece;`, `unset($piece);$s.=$piece;`, `$alias=&$piece;$s.=$piece;`, `global $x;$s.=$piece;`, `extract($data);$s.=$piece;`, `function nested(){}$s.=$piece;`, `$arrow=fn()=>1;$s.=$piece;`, `$s.=$piece;unknown($x);`, `copy($piece);if($piece!==''){$s.=$piece;}`} {
		g, c := processingSetup(t, `<?php function copy($x){return $x;}function f(string $piece){$s='';`+body+`}`)
		var a *syntax.Assign
		syntax.Inspect(c.body, func(n syntax.Node) bool {
			if x, ok := n.(*syntax.Assign); ok && x.Op.Kind == syntax.TConcatEqual {
				a = x
			}
			return true
		})
		g.fragmentString(c, a.Value, a)
	}
	g, c := processingSetup(t, `<?php function f(string $piece){$s='';$s.=$piece;}`)
	var a *syntax.Assign
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if x, ok := n.(*syntax.Assign); ok && x.Op.Kind == syntax.TConcatEqual {
			a = x
		}
		return true
	})
	g.budget = 0
	g.fragmentString(c, a.Value, a)
	g.budget = 0
	g.fragmentBindingStable(c, "$piece", a, nil)
	_, expr := regexTestExpression(`$o->piece`)
	g.budget = 8192
	if g.fragmentString(c, expr, a) {
		t.Fatal("property fragment")
	}
	_, expr = regexTestExpression(`'x'`)
	if !g.fragmentString(c, expr, a) {
		t.Fatal("literal")
	}
	for _, src := range []string{`$x===''`, `is_int($x)`, `is_string($x)&&$flag`} {
		f, expr := regexTestExpression(src)
		cc := &scanCallable{file: f, resolver: names.New(f)}
		g.fragmentTypeGuard(cc, expr, "$x")
	}
	_, expr = regexTestExpression(`$a[0]`)
	if g.consumerNonempty(c, &syntax.Assign{Var: &syntax.Variable{Name: "s"}, Value: expr, Op: syntax.TokenRef{Kind: syntax.TEqual}}) {
		t.Fatal("nonappend")
	}
}

func TestProcessingByteBoundaries(t *testing.T) {
	for _, control := range []string{`$i=1;$i<strlen($text);$i++`, `$i=0;$i<=strlen($text);$i++`, `$i=0;$i<4;$i++`, `$i=0;$i<count($text);$i++`, `$i=0;$i<strlen($other);$i++`, `$i=0;$i<strlen($text);$i--`, `$i=0;$i<strlen($text);$i++,$j++`} {
		src := `<?php function f(string $text){$s='';for(` + control + `){$s.=$text[$i];strpos($s,'x');}}`
		if facts := processingFacts(src, GrowingStringRescan); len(facts) != 0 {
			t.Fatal(src, facts)
		}
	}
	for _, body := range []string{`$i++;$s.=$text[$i];`, `$text='';$s.=$text[$i];`} {
		src := `<?php function f(string $text){$s='';for($i=0;$i<strlen($text);$i++){` + body + `strpos($s,'x');}}`
		if facts := processingFacts(src, GrowingStringRescan); len(facts) != 0 {
			t.Fatal(src, facts)
		}
	}
	src := `<?php function f(string $text){$s='';for($i=0;$i<strlen($text);$i++){$s.=$text[$i];strpos($s,'x');}}`
	g, c := processingSetup(t, src)
	var a *syntax.Assign
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if x, ok := n.(*syntax.Assign); ok && x.Op.Kind == syntax.TConcatEqual {
			a = x
		}
		return true
	})
	for budget := 0; budget < 201; budget++ {
		g.budget = budget
		g.consumerByte(c, a.Value, a)
	}
}
