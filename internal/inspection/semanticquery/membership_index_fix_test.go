package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

type membershipFixProbe struct{}

func (membershipFixProbe) ID() string               { return "RepeatedMembershipScan" }
func (membershipFixProbe) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (membershipFixProbe) Semantic()                {}
func (membershipFixProbe) Check(ctx *analysis.Context, n syntax.Node) {
	call := n.(*syntax.FuncCall)
	for p := call.Parent(); p != nil; p = p.Parent() {
		if loop, ok := p.(*syntax.Foreach); ok {
			if fix, ok := MembershipLoopIndexFix(ctx, loop, call, "fixed", func(*syntax.FuncCall) bool { return true }); ok {
				ctx.ReportNode(call, "fixed", fix)
			}
			return
		}
	}
}

func TestMembershipFixRejectedShapes(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{membershipFixProbe{}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"RepeatedMembershipScan"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		`<?php function f(array $xs,array $hay){foreach($xs as $x){echo in_array($x,($hay),true);}}`,
		`<?php function f(array $xs,array $hay){foreach($xs as $x){echo in_array($hay,$hay,true);}}`,
		`<?php function f(array $xs,array $hay){if($xs)foreach($xs as $x){echo in_array($x,$hay,true);}}`,
		`<?php foreach([1] as $x){echo in_array($x,$hay,true);}`,
		`<?php function f(array $xs,array $hay){foreach($xs as $x){$callback=function(){return 1;};echo in_array($hay,$hay,true);}}`,
	} {
		got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestMembershipFixedLists(t *testing.T) {
	for _, before := range []string{"", `echo 1;`, `touch();`, `$other=[];`, `$hay=unknown();`, `$hay=[...$xs];`, `$hay=[];`} {
		f := syntax.ParseBest("a.php", []byte(`<?php function f(array $xs){`+before+`foreach($xs as $x){}}`), syntax.Options{})
		fn := f.Stmts[0].(*syntax.Function)
		loop := fn.Body.Stmts[len(fn.Body.Stmts)-1].(*syntax.Foreach)
		hay := syntax.ParseBest("v.php", []byte(`<?php $hay;`), syntax.Options{}).Stmts[0].(*syntax.ExprStmt).Expr
		got := MembershipFixedLocalList(&analysis.Context{File: f}, loop, hay)
		if got != (before == `$hay=[];`) {
			t.Fatal(before, got)
		}
		if MembershipFixedLocalList(&analysis.Context{File: f}, loop, &syntax.Array{}) {
			t.Fatal("nonvariable")
		}
	}
}

func TestMembershipNameInventory(t *testing.T) {
	f := syntax.ParseBest("a.php", []byte(`<?php function f(){ $__custosMembership0_0Items=1; $nested=function(){$__custosMembership0_1State=1;};}`), syntax.Options{})
	ctx := &analysis.Context{File: f}
	if got := MembershipIndexPrefix(ctx, f.Stmts[0], 0); got != "$__custosMembership0_2" {
		t.Fatal(got)
	}
	if got := MembershipIndexPrefix(ctx, f.Stmts[0], 0); got != "$__custosMembership0_2" {
		t.Fatal(got)
	}
}
