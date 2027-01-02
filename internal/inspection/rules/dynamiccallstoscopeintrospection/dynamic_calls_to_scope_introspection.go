package dynamiccallstoscopeintrospection

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// dynamicCallsToScopeIntrospection reports indirect invocations (variable
// callee or callback string) of functions that touch the caller's scope.
type dynamicCallsToScopeIntrospection struct{}

func (dynamicCallsToScopeIntrospection) ID() string { return "DynamicCallsToScopeIntrospection" }
func (dynamicCallsToScopeIntrospection) Semantic()  {}
func (dynamicCallsToScopeIntrospection) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFuncCall}
}

// scopeSensitive is set S of the spec.
var scopeSensitive = map[string]bool{
	"compact": true, "extract": true, "func_get_args": true, "func_get_arg": true,
	"func_num_args": true, "get_defined_vars": true, "mb_parse_str": true, "parse_str": true,
}

func (dynamicCallsToScopeIntrospection) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.PHP.Below(phpversion.PHP71) { // E1
		return
	}
	call := n.(*syntax.FuncCall)
	var target syntax.Expr
	if _, _, ok := astquery.FuncNamePart(call); !ok { // D1
		target = call.Name
	} else { // D2
		target = semanticquery.CallbackArgument(ctx, call)
	}
	if target == nil || target.Span().Start == target.Span().End {
		return
	}
	var lit *syntax.Literal
	if l, ok := syntax.UnwrapParens(target).(*syntax.Literal); ok && l.LitKind == syntax.LitString { // D3
		lit = l
	} else { // D4
		vals, known := semanticquery.LocalValuesReaching(ctx.Types(), target)
		if !known {
			return
		}
		for _, v := range vals {
			l, ok := v.(*syntax.Literal)
			if !ok || l.LitKind != syntax.LitString {
				continue
			}
			if lit != nil {
				return // E6
			}
			lit = l
		}
	}
	if lit == nil {
		return
	}
	val, _ := astquery.StringLiteralValue(lit.Raw) // D5
	val = strings.TrimPrefix(val, `\`)
	if !scopeSensitive[strings.ToLower(val)] {
		return
	}
	ctx.ReportNode(target, "Call '"+val+"' directly: it reads the caller scope and cannot be invoked indirectly since PHP 7.1.")
}
