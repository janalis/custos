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

// callbackIndex is table C of the spec.
var callbackIndex = map[string]int{
	"call_user_func": 0, "call_user_func_array": 0, "array_map": 0,
	"array_filter": 1, "array_reduce": 1, "array_walk": 1, "array_walk_recursive": 1,
}

func (dynamicCallsToScopeIntrospection) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.PHP.Below(phpversion.PHP71) { // E1
		return
	}
	call := n.(*syntax.FuncCall)
	var target syntax.Expr
	if _, part, ok := astquery.FuncNamePart(call); !ok { // D1
		target = call.Name
	} else if idx, ok := callbackIndex[strings.ToLower(part)]; ok && ctx.GlobalFunctionName(call) != "" { // D2
		if call.Args == nil || len(call.Args.Args) < idx+1 {
			return
		}
		arg, ok := call.Args.Args[idx].(*syntax.Arg)
		if !ok || arg.Unpack {
			return
		}
		target = arg.Value
	} else {
		return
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
