// Package sqlitenullbindingdiscardsvalue implements the native
// SqliteNullBindingDiscardsValue inspection.
package sqlitenullbindingdiscardsvalue

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Pass null when using the SQLite null binding type."

type rule struct{}

// New returns the SqliteNullBindingDiscardsValue inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SqliteNullBindingDiscardsValue" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KMethodCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	c := n.(*syntax.MethodCall)
	if !semanticquery.NativeMethod(ctx, c, "SQLite3Stmt", "bindValue") {
		return
	}
	t := semanticquery.CallArgument(c.Args, 2, "type")
	if !semanticquery.ReadsGlobalConstant(ctx, t, "SQLITE3_NULL") {
		return
	}
	arg := semanticquery.CallArgument(c.Args, 1, "value")
	if referenceEscapes(ctx, c, arg) {
		return
	}
	v := semanticquery.NativeValue(ctx, arg)
	switch x := v.(type) {
	case *syntax.Literal:
		if x.LitKind == syntax.LitString || x.LitKind == syntax.LitInt || x.LitKind == syntax.LitFloat {
			ctx.ReportNode(c, message)
		}
	case *syntax.ConstFetch:
		if strings.EqualFold(x.Name.Value, "true") || strings.EqualFold(x.Name.Value, "false") {
			ctx.ReportNode(c, message)
		}
	}
}

// referenceEscapes reports whether the bound variable is captured by
// reference by a closure, or stored by reference in an array, anywhere in the
// lexical scope of the call. Such an alias can rewrite the variable without a
// visible assignment, so its last literal no longer proves the bound value.
func referenceEscapes(ctx *analysis.Context, at syntax.Node, arg syntax.Expr) bool {
	v, ok := syntax.UnwrapParens(arg).(*syntax.Variable)
	if !ok {
		return false
	}
	name := ctx.Text(v)
	scope := syntax.EnclosingVariableScopeIn(ctx.File, at)
	found := false
	visit := func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Closure:
			for _, u := range x.Uses {
				found = found || u.ByRef && ctx.Text(u.Var) == name
			}
			// A nested closure body is another variable scope.
			return n == scope
		case *syntax.Function, *syntax.ClassLike:
			return n == scope
		case *syntax.ArrayItem:
			found = found || x.ByRef && x.Value != nil && ctx.Text(syntax.UnwrapParens(x.Value)) == name
		}
		return !found
	}
	if scope == nil {
		syntax.InspectFile(ctx.File, visit)
	} else {
		syntax.Inspect(scope, visit)
	}
	return found
}
