package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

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
