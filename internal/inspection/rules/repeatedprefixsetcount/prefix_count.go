package repeatedprefixsetcount

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// inspect matches a complete byte-prefix or byte-suffix set scan and
// supplies a guarded trie rewrite. The returned node is the outer foreach.
func inspect(ctx *analysis.Context, n syntax.Node) syntax.Node {
	if !ctx.PHP.AtLeast(phpversion.PHP80) {
		return nil
	}
	switch fn := n.(type) {
	case *syntax.Function:
		if fn.ByRef {
			return nil
		}
	case *syntax.Method:
		if fn.ByRef {
			return nil
		}
	case *syntax.Closure:
		if fn.ByRef {
			return nil
		}
		for _, capture := range fn.Uses {
			if capture.ByRef {
				return nil
			}
		}
	default:
		return nil
	}
	body := syntax.FuncLikeBody(n)
	params := syntax.FuncLikeParams(n)
	if body == nil || len(body.Stmts) != 3 || len(params) != 2 {
		return nil
	}
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(trieText(ctx, p.Type), "array") {
			return nil
		}
	}
	input, patterns := params[0].Var.Name, params[1].Var.Name
	init := astquery.PlainAssignStmt(body.Stmts[0])
	if init == nil {
		return nil
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || !ok || len(empty.Items) != 0 {
		return nil
	}
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != input {
		return nil
	}
	text := astquery.BareVariableName(outer.Value)
	stmts := astquery.StatementList(outer.Body)
	if len(stmts) != 3 {
		return nil
	}
	flagInit := astquery.PlainAssignStmt(stmts[0])
	if flagInit == nil || !trieInteger(flagInit.Value) {
		return nil
	}
	flag := astquery.BareVariableName(flagInit.Var)
	inner, ok := stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || astquery.BareVariableName(inner.Expr) != patterns {
		return nil
	}
	pattern := astquery.BareVariableName(inner.Value)
	tests := astquery.StatementList(inner.Body)
	if len(tests) != 1 {
		return nil
	}
	test, ok := tests[0].(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return nil
	}
	builtin := "str_starts_with"
	call, _ := semanticquery.GlobalCall(ctx, test.Cond, builtin)
	if call == nil || call.Args == nil || len(call.Args.Args) != 2 {
		return nil
	}
	for i, name := range []string{text, pattern} {
		arg, ok := call.Args.Args[i].(*syntax.Arg)
		if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || astquery.BareVariableName(arg.Value) != name {
			return nil
		}
	}
	matched := astquery.StatementList(test.Body)
	if len(matched) != 1 {
		return nil
	}
	stmt, ok := matched[0].(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	inc, ok := stmt.Expr.(*syntax.IncDec)
	if !ok || inc.Op.Kind != syntax.TInc || astquery.BareVariableName(inc.Var) != flag {
		return nil
	}
	appendResult := astquery.PlainAssignStmt(stmts[2])
	if appendResult == nil || astquery.BareVariableName(appendResult.Value) != flag {
		return nil
	}
	target, ok := appendResult.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Dim != nil || target.Curly || astquery.BareVariableName(target.Var) != out {
		return nil
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return nil
	}
	names := []string{input, patterns, out, text, pattern, flag}
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || name == "this" || syntax.Superglobal(name) || seen[name] {
			return nil
		}
		seen[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && seen[capture.Var.Name] {
				return nil
			}
		}
	}
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, outer, outer.Expr, nil) || !semanticquery.LoopLocalUnmodifiedExcept(ctx, outer, inner.Expr, nil) || astquery.HasComment(ctx.File, body.Span()) {
		return nil
	}
	return outer
}

func trieText(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func trieInteger(e syntax.Expr) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == "0"
}
