// Package neverfunctionfallsthrough implements the native NeverFunctionFallsThrough inspection.
package neverfunctionfallsthrough

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Terminate every path in the never function."

type rule struct{}

// New returns the NeverFunctionFallsThrough inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "NeverFunctionFallsThrough" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.PHP.Below(phpversion.PHP81) {
		return
	}
	var ret syntax.Expr
	var body *syntax.Block
	switch x := n.(type) {
	case *syntax.Function:
		ret = x.ReturnType
		body = x.Body
	case *syntax.Method:
		ret = x.ReturnType
		body = x.Body
	case *syntax.Closure:
		ret = x.ReturnType
		body = x.Body
	}
	if ret == nil || body == nil || !strings.EqualFold(ctx.Text(ret), "never") || syntax.Terminates(body) {
		return
	}
	unknown := false
	explicit := false

	budget := 256
	syntax.Inspect(body, func(x syntax.Node) bool {
		budget--
		if budget < 0 {
			unknown = true
			return false
		}
		if x != body && syntax.IsVariableScope(x) {
			return false
		}
		switch x := x.(type) {
		case *syntax.Return:
			explicit = true
		case *syntax.Goto, *syntax.BadStmt:
			unknown = true
		case *syntax.FuncCall, *syntax.MethodCall, *syntax.StaticCall:
			ret, known := callReturn(ctx, x)
			if !known {
				unknown = true
			} else if ret == "never" {
				if _, direct := x.Parent().(*syntax.ExprStmt); !direct {
					unknown = true
				}
			}
		case *syntax.Exit, *syntax.Throw:
			if _, direct := x.Parent().(*syntax.ExprStmt); !direct {
				unknown = true
			}
		case *syntax.While:
			if !syntax.Terminates(x) && neverFalse(ctx, x.Cond) {
				unknown = true
			}
		case *syntax.DoWhile:
			if !syntax.Terminates(x) && neverFalse(ctx, x.Cond) {
				unknown = true
			}
		case *syntax.For:
			// Only the last condition expression decides whether the loop continues.
			if len(x.Cond) > 0 && !syntax.Terminates(x) && neverFalse(ctx, x.Cond[len(x.Cond)-1]) {
				unknown = true
			}
		}
		return true
	})
	if unknown || explicit {
		return
	}
	// The scan above bounds the body, so this proof needs no budget.
	if !syntax.TerminatesCalling(body, func(call syntax.Expr) bool {
		ret, _ := callReturn(ctx, call)
		return ret == "never"
	}) {
		ctx.ReportNode(ret, message)
	}
}

// neverFalse reports whether a loop condition cannot be shown to turn false:
// it is a known truthy value, or an expression built only from literals,
// constants and operators whose value is not evaluated here. Such a loop may
// never be left through its condition, so it cannot prove a fall-through.
func neverFalse(ctx *analysis.Context, cond syntax.Expr) bool {
	if value, known := semanticquery.NativeTruth(ctx, cond); known {
		return value
	}
	constant := true
	syntax.Inspect(cond, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.Literal, *syntax.ConstFetch, *syntax.ClassConstFetch, *syntax.Name, *syntax.Identifier,
			*syntax.Unary, *syntax.Binary, *syntax.Ternary, *syntax.Paren:
		default:
			constant = false
		}
		return constant
	})
	return constant
}

func callReturn(ctx *analysis.Context, n syntax.Node) (string, bool) {
	switch c := n.(type) {
	case *syntax.FuncCall:
		fn := ctx.Types().ResolveFunction(c)
		if fn != nil {
			return fn.Return, true
		}
	case *syntax.MethodCall:
		id, ok := c.Name.(*syntax.Identifier)
		classes := ctx.TypeOf(c.Var).Classes()
		if ok && len(classes) == 1 {
			m := ctx.Index().FindMethod(classes[0], id.Value, ctx.PHP)
			if m != nil {
				return m.Return, true
			}
		}
	case *syntax.StaticCall:
		id, ok := c.Name.(*syntax.Identifier)
		if ok {
			m := ctx.Index().FindMethod(semanticquery.StaticCallClass(ctx, c.Class), id.Value, ctx.PHP)
			if m != nil {
				return m.Return, true
			}
		}
	}
	return "", false
}
