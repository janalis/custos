package semanticquery

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

type effectAuditProbe struct {
	check func(*analysis.Context, *syntax.Foreach)
}

func (effectAuditProbe) ID() string               { return "LoopInvariantArrayKeys" }
func (effectAuditProbe) Semantic()                {}
func (effectAuditProbe) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KForeach} }
func (r effectAuditProbe) Check(ctx *analysis.Context, n syntax.Node) {
	r.check(ctx, n.(*syntax.Foreach))
}

func TestLoopEffectsExtraBoundaries(t *testing.T) {
	cases := []struct {
		body   string
		stable bool
	}{
		{`foreach($items as $item){array_keys($a);}`, true},
		{`foreach($items as $item){$a[]=1;array_keys($a);}`, false},
		{`$alias=&$a;foreach($items as $item){array_keys($a);}`, false},
		{`global $a;foreach($items as $item){array_keys($a);}`, false},
		{`static $a;foreach($items as $item){array_keys($a);}`, false},
		{`$alias=[&$a];foreach($items as $item){array_keys($a);}`, false},
		{`$fn=function() use(&$a){};foreach($items as $item){array_keys($a);}`, false},
		{`$fn=function(){};foreach($items as $item){array_keys($a);}`, true},
		{`foreach($items as $item){$$key=1;array_keys($a);}`, false},
		{`foreach($items as $item){eval('');array_keys($a);}`, false},
		{`foreach($items as $item){include 'other.php';array_keys($a);}`, false},
		{`foreach($items as $item){label: array_keys($a);}`, false},
		{`foreach($items as $item){try{}catch(\Exception $a){}array_keys($a);}`, false},
		{`foreach($items as $item){$a++;array_keys($a);}`, false},
		{`foreach($items as $item){$object->run($a);array_keys($a);}`, false},
		{`foreach($items as $item){Unknown::run($a);array_keys($a);}`, false},
		{`foreach($items as $item){new Unknown($a);array_keys($a);}`, false},
		{`foreach($items as $item){unknown($a);array_keys($a);}`, false},
		{`foreach($items as $item){array_walk($a,fn($v)=>$v);array_keys($a);}`, false},
		{`foreach($items as $item){reset($a);array_keys($a);}`, false},
		{`foreach($items as $item){$object->field=1;array_keys($a);}`, true},
		{`foreach($items as $item){$x[0]=1;array_keys($a);}`, true},
	}
	for _, c := range cases {
		t.Run(c.body, func(t *testing.T) {
			calls := 0
			r := effectAuditProbe{func(ctx *analysis.Context, loop *syntax.Foreach) {
				calls++
				var operand syntax.Expr
				syntax.Inspect(loop, func(n syntax.Node) bool {
					if call, ok := n.(*syntax.FuncCall); ok && NativeBuiltinName(ctx, call) == "array_keys" {
						operand = call.Args.Args[0].(*syntax.Arg).Value
					}
					return true
				})
				if operand == nil {
					t.Fatal("operand")
				}
				got := LoopInvariantLocal(ctx, loop, operand, LoopContentStable)
				if got != c.stable {
					t.Fatalf("got %v want %v", got, c.stable)
				}
				if LoopInvariantLocalExcept(ctx, loop, nil, LoopContentStable, nil) {
					t.Fatal("nil operand")
				}
				first, second := LoopEffectSummary(ctx, loop), LoopEffectSummary(ctx, loop)
				if first != second {
					t.Fatal("memo not shared")
				}
			}}
			e, err := analysis.NewEngine([]analysis.Rule{r}, analysis.Config{Only: []string{r.ID()}})
			if err != nil {
				t.Fatal(err)
			}
			src := "<?php function f(array $items,array $a,int $key){" + c.body + "}"
			f := syntax.ParseBest("effect.php", []byte(src), syntax.Options{})
			if len(f.Errors) > 0 {
				t.Fatal(f.Errors)
			}
			e.Analyze(f)
			if calls == 0 {
				t.Fatal("not called")
			}
		})
	}
}

func TestLoopEffectsDirectBoundaries(t *testing.T) {
	f := syntax.ParseBest("roots.php", []byte(`<?php $a[0];$a->p;$$name;42;`), syntax.Options{})
	for _, s := range f.Stmts {
		loopRoot(s.(*syntax.ExprStmt).Expr)
	}
	ctx := &analysis.Context{File: f}
	if buildLoopEffects(ctx, f).Complete {
		t.Fatal("not loop")
	}
	if LoopInvariantLocal(ctx, f, f.Stmts[0].(*syntax.ExprStmt).Expr, LoopContentStable) {
		t.Fatal("not local")
	}
	if loopNoEscapeReference("not_known") || !loopNoEscapeReference("sort") {
		t.Fatal("reference classification")
	}
	if !literalKeyValue(f.Stmts[3].(*syntax.ExprStmt).Expr) || literalKeyValue(nil) {
		t.Fatal("literal classification")
	}
}

func TestLoopEffectsBudget(t *testing.T) {
	src := "<?php function f(){" + strings.Repeat("$x=1;", loopEffectBudget) + "foreach([] as $x){}}"
	f := syntax.ParseBest("large.php", []byte(src), syntax.Options{})
	scope := f.Stmts[0].(*syntax.Function)
	ctx := &analysis.Context{File: f}
	if got := buildLoopScopeEffects(ctx, scope); got.Complete || !got.wild {
		t.Fatal("work limits not enforced")
	}
}

func TestLoopKeysAdditionalCertificates(t *testing.T) {
	cases := []struct {
		change string
		want   bool
	}{
		{`if(isset($a[0])){$a[0]=2;}`, true},
		{`if(isset($a[$key])){$key++;$a[$key]=2;}`, false},
		{`if(isset($a[$key])){do{$a[$key]=1;}while(++$key<2);}`, false},
		{`if(isset($a[$key])){while($key<2){$a[$key]=1;$key++;}}`, false},
		{`if(isset($a[$key])){for(;$key<2;$key++){$a[$key]=1;}}`, false},
		{`if(isset($a[$key])){for(;++$key<2;){$a[$key]=1;}}`, false},
		{`if(isset($a[$key])){foreach($keys as $key){$a[$key]=1;}}`, false},
		{`do{if(isset($a[$key])){$a[$key]=1;}}while(++$key<2);`, true},
		{`if(isset($a[0])){do{$a[0]=1;}while($ready);}`, true},
		{`if(isset($a[$key])){$a[$key]=$key++;}`, false},
		{`if(isset($a[$key])){$a[$key]=++$key;}`, false},
		{`if(isset($a[$key])){$a[$key]=($key=1);}`, false},
		{`if(isset($a[$key])){$a[$key]=($ready?$key++:1);}`, false},
		{`if(isset($a[$key])){$a[$key]=(function()use(&$key){return $key++;})();}`, false},
		{`foreach($items as &$key){if(isset($a[$key])){$a[$key]=external();}}`, false},
		{`if(isset($a[$key])){$a[$key+1]=2;}`, false},
		{`if(isset($a[$keys[0]])){$a[$keys[0]]=2;}`, false},
		{`if(isset($a[$key])){$a[0][$key]=2;}`, false},
		{`if($ready){$a[$key]=2;}`, false},
		{`if($a[$key]===1){$a[$key]=2;}`, true},
		{`if(1===$a[$key]){$a[$key]=2;}`, true},
		{`if($a[$key]!==null){$a[$key]=2;}`, true},
		{`if($a[$key]===null){}else{$a[$key]=2;}`, true},
		{`if($ready===true){$a[$key]=2;}`, false},
		{`$alias=&$key;if(isset($a[$key])){$a[$key]=2;}`, false},
	}
	for _, c := range cases {
		e, err := analysis.NewEngine([]analysis.Rule{invariantProbe{"keys"}}, analysis.Config{Only: []string{"LoopInvariantArrayKeys"}})
		if err != nil {
			t.Fatal(err)
		}
		src := "<?php function f(array $items,int $key,array $keys,bool $ready){$a=[1];foreach($items as $item){" + c.change + "$out[]=array_keys($a);}}"
		got := e.Analyze(syntax.ParseBest("keys.php", []byte(src), syntax.Options{}))
		if (len(got) > 0) != c.want {
			t.Fatalf("%s: %v", src, got)
		}
	}
}

func TestLoopPureIntrinsicClassification(t *testing.T) {
	body := `in_array($key,$a,true);in_array($key,$a,false);in_array($key,$a,$ready);in_array(needle:$key,haystack:$a,strict:true);in_array($key,$a,...$a);in_array($key,$a);is_int(1);is_string($text);array_merge($a,[1]);array_merge($text);array_merge(...$a);array_merge(foo:$a);strrev(foo:$text);strrev(...$a);strrev($a[0]);strlen($text);count($a);array_sum([1]);array_sum([&$key]);array_sum([1+2]);array_sum(["x"]);min([]);max([1]);count($text);unknown();`
	want := map[string]bool{"in_array($key,$a,true)": true, "is_int(1)": true, "is_string($text)": true, "array_merge($a,[1])": true, "strlen($text)": true, "count($a)": true, "array_sum([1])": true, "array_sum([1+2])": true, "max([1])": true}
	checked := 0
	r := effectAuditProbe{func(ctx *analysis.Context, loop *syntax.Foreach) {
		syntax.Inspect(ctx.File, func(n syntax.Node) bool {
			if call, ok := n.(*syntax.FuncCall); ok {
				text := string(ctx.File.Src[call.Span().Start:call.Span().End])
				got := loopPureCall(ctx, call, NativeBuiltinName(ctx, call))
				if got != want[text] {
					t.Fatalf("%s classified %v", text, got)
				}
				checked++
			}
			return true
		})
		if LoopInvariantLocal(ctx, loop, loop.Value, LoopContentStable) {
			t.Fatal("iteration variable changed")
		}
	}}
	e, err := analysis.NewEngine([]analysis.Rule{r}, analysis.Config{Only: []string{r.ID()}})
	if err != nil {
		t.Fatal(err)
	}
	f := syntax.ParseBest("pure.php", []byte("<?php function f(array $a,string $text,int $key){"+body+"foreach([] as $item){}}"), syntax.Options{})
	e.Analyze(f)
	if checked != 25 {
		t.Fatal("missing call checks", checked)
	}
}

func TestLoopScopeAliasAndDeclarationBoundaries(t *testing.T) {
	for _, src := range []string{
		`<?php declare(ticks=1);function f(&$a){foreach($a as &$item){}}`,
		`<?php function f(){declare(ticks=1){foreach([] as $item){}}}`,
		`<?php $c=function()use(&$a){foreach([] as $item){}};`,
		`<?php function f(){global $$key;foreach([] as $item){}}`,
	} {
		f := syntax.ParseBest("scope.php", []byte(src), syntax.Options{})
		ctx := &analysis.Context{File: f}
		found := false
		syntax.Inspect(f, func(n syntax.Node) bool {
			switch n.(type) {
			case *syntax.Function, *syntax.Closure:
				summary := buildLoopScopeEffects(ctx, n)
				found = true
				if !summary.wild && len(summary.shared) == 0 {
					t.Fatalf("missing alias barrier %s", src)
				}
			}
			return true
		})
		if !found {
			t.Fatal("no scope")
		}
	}
	f := syntax.ParseBest("argument.php", []byte(`<?php unknown($a=[]);`), syntax.Options{})
	var assignment *syntax.Assign
	syntax.Inspect(f, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok {
			assignment = a
		}
		return true
	})
	if !loopArgument(assignment) {
		t.Fatal("argument write")
	}
	f = syntax.ParseBest("prior.php", []byte(`<?php function f(){$a[0]=1;foreach([] as $item){}}`), syntax.Options{})
	var loop *syntax.Foreach
	syntax.Inspect(f, func(n syntax.Node) bool {
		if l, ok := n.(*syntax.Foreach); ok {
			loop = l
		}
		return true
	})
	if !buildLoopEffects(&analysis.Context{File: f}, loop).Complete {
		t.Fatal("complete scope")
	}
	f = syntax.ParseBest("truth.php", []byte(`<?php true;false;null;`), syntax.Options{})
	if !literalKeyValue(f.Stmts[0].(*syntax.ExprStmt).Expr) || !literalKeyValue(f.Stmts[1].(*syntax.ExprStmt).Expr) || literalKeyValue(f.Stmts[2].(*syntax.ExprStmt).Expr) {
		t.Fatal("truth classification")
	}
}

func TestLoopDiagnosticProofBoundaries(t *testing.T) {
	for _, body := range []string{`foreach($items as $item){unknown();}`, `foreach($items as $item){$a=[];}`, `$alias=&$a;foreach($items as $item){}`, `foreach($items as $item){$a=[];}`} {
		r := effectAuditProbe{func(ctx *analysis.Context, loop *syntax.Foreach) {
			var operand syntax.Expr
			syntax.Inspect(ctx.File, func(n syntax.Node) bool {
				if v, ok := n.(*syntax.Variable); ok && v.Name == "a" {
					operand = v
				}
				return true
			})
			if LoopLocalUnmodifiedExcept(ctx, loop, nil, nil) {
				t.Fatal("invalid operand")
			}
			got := LoopLocalUnmodifiedExcept(ctx, loop, operand, nil)
			want := strings.Contains(body, "unknown")
			if got != want {
				t.Fatal(body, got)
			}
			var allowed syntax.Node
			syntax.Inspect(loop, func(n syntax.Node) bool {
				if a, ok := n.(*syntax.Assign); ok {
					allowed = a
				}
				return true
			})
			if allowed != nil {
				if !LoopLocalUnmodifiedExcept(ctx, loop, operand, allowed) || !LoopInvariantLocalExcept(ctx, loop, operand, LoopContentStable, allowed) {
					t.Fatal("candidate write not excluded")
				}
			}
		}}
		e, err := analysis.NewEngine([]analysis.Rule{r}, analysis.Config{Only: []string{r.ID()}})
		if err != nil {
			t.Fatal(err)
		}
		e.Analyze(syntax.ParseBest("diag.php", []byte("<?php function f(array $a,array $items){"+body+"}"), syntax.Options{}))
	}
}

func TestLoopKnownReferenceCallees(t *testing.T) {
	probeFrozen(t, `<?php final class Touch {function __construct(&$a){} function act(&$a){} static function change(&$a){}}function probe($x){} function f(Touch $o,array $a,array $items){foreach($items as $item){$o->act($a);Touch::change($a);new Touch($a);unknown(&$a);probe(1);}}`, func(ctx *analysis.Context, call *syntax.FuncCall) {
		var loop *syntax.Foreach
		for n := call.Parent(); n != nil; n = n.Parent() {
			if l, ok := n.(*syntax.Foreach); ok {
				loop = l
				break
			}
		}
		if loop == nil {
			t.Fatal("no loop")
		}
		summary := LoopEffectSummary(ctx, loop)
		if !summary.shared["a"] {
			t.Fatal("reference escaped")
		}
	})
}

func TestDynamicKeyCertificateFails(t *testing.T) {
	f := syntax.ParseBest("key.php", []byte(`<?php function f(){foreach([] as $item){if(isset($a[$$key])){$a[$$key]=1;}}}`), syntax.Options{})
	var loop *syntax.Foreach
	var assignment *syntax.Assign
	syntax.Inspect(f, func(n syntax.Node) bool {
		if l, ok := n.(*syntax.Foreach); ok {
			loop = l
		}
		if a, ok := n.(*syntax.Assign); ok {
			assignment = a
		}
		return true
	})
	summary := &LoopEffects{loop: loop, shared: map[string]bool{}}
	if existingKeyWrite(&analysis.Context{File: f}, summary, loopEffect{node: assignment, target: assignment.Var}) {
		t.Fatal("dynamic key certified")
	}
}

func TestLoopReferenceReturnScopes(t *testing.T) {
	for _, source := range []string{
		`<?php function &run(array $items,array $a){foreach($items as $item){array_keys($a);yield $a;}}`,
		`<?php class Example{function &run(array $items,array $a){foreach($items as $item){array_keys($a);yield $a;}}}`,
		`<?php $run=function &(array $items,array $a){foreach($items as $item){array_keys($a);yield $a;}};`,
	} {
		e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{"keys"}}, analysis.Config{Only: []string{"LoopInvariantArrayKeys"}})
		if got := e.Analyze(syntax.ParseBest("reference.php", []byte(source), syntax.Options{})); len(got) != 0 {
			t.Fatalf("reference-return scope certified: %+v", got)
		}
	}
	// Arrow functions and property hooks can return references too. Their
	// summaries must reject proofs even when queried without a loop body.
	for _, scope := range []syntax.Node{&syntax.ArrowFunction{ByRef: true}, &syntax.PropertyHook{ByRef: true}} {
		f := syntax.ParseBest("reference.php", []byte("<?php"), syntax.Options{})
		ctx := &analysis.Context{File: f}
		if !buildLoopScopeEffects(ctx, scope).wild {
			t.Fatalf("%T reference scope certified", scope)
		}
	}
}
