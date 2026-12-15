// Package repeatedarraysearch implements the native RepeatedArraySearch inspection.
package repeatedarraysearch

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index first matching keys: O(n*m) strict searches become expected O(n+m) with O(m) auxiliary space; preserve original keys and false for missing values."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedArraySearch" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	loop, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	ctx.ReportNode(loop, message)
}

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.Foreach, bool) {
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(ctx.File, fn.Body.Span()) {
		return nil, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
			return nil, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return nil, false
		}
	}
	if hasDeclare(ctx.File) {
		return nil, false
	}

	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return nil, false
	}
	empty, ok := init.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return nil, false
	}
	output := astquery.BareVariableName(init.Var)
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || astquery.BareVariableName(loop.Expr) != fn.Params[0].Var.Name {
		return nil, false
	}
	names := map[string]bool{}
	for _, name := range []string{output, fn.Params[0].Var.Name, fn.Params[1].Var.Name, astquery.BareVariableName(loop.Value)} {
		if name == "" || names[name] || syntax.Superglobal(name) {
			return nil, false
		}
		names[name] = true
	}
	append := astquery.PlainAssignStmt(astquery.SoleStatement(loop.Body))
	if append == nil {
		return nil, false
	}
	dst, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || astquery.BareVariableName(dst.Var) != output {
		return nil, false
	}
	call, _ := semanticquery.GlobalCall(ctx, append.Value, "array_search")
	if call == nil || call.Args == nil || len(call.Args.Args) != 3 {
		return nil, false
	}
	args := make([]*syntax.Arg, 3)
	for i, n := range call.Args.Args {
		arg, ok := n.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
			return nil, false
		}
		args[i] = arg
	}
	strict, ok := args[2].Value.(*syntax.ConstFetch)
	if !ok || !strings.EqualFold(string(ctx.File.Src[strict.Span().Start:strict.Span().End]), "true") || astquery.BareVariableName(args[0].Value) != astquery.BareVariableName(loop.Value) || astquery.BareVariableName(args[1].Value) != fn.Params[1].Var.Name {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != output {
		return nil, false
	}
	return loop, true
}

type declareKey struct{}

func hasDeclare(file *syntax.File) bool {
	return file.Memo(declareKey{}, func() any {
		for _, token := range file.Tokens {
			if token.Kind == syntax.TDeclare {
				return true
			}
		}
		return false
	}).(bool)
}
