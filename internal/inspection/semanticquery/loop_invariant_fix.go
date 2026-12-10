package semanticquery

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// LoopInvariantComputation identifies a repeated native computation and supplies
// a lazy cache only when its operand has a complete stability proof.
func LoopInvariantComputation(ctx *analysis.Context, call *syntax.FuncCall, family string) (bool, []diagnostic.Fix) {
	name := NativeBuiltinName(ctx, call)
	mode := LoopContentStable
	switch family {
	case "aggregate":
		if name != "array_sum" && name != "min" && name != "max" {
			return false, nil
		}
	case "keys":
		if name != "array_keys" {
			return false, nil
		}
		mode = LoopKeysStable
		if invariantKeyMembership(ctx, call) {
			return false, nil
		}
	case "string":
		if name != "strrev" && name != "str_rot13" && name != "bin2hex" {
			return false, nil
		}
	default:
		return false, nil
	}
	if call.Args == nil || len(call.Args.Args) != 1 {
		return false, nil
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
		return false, nil
	}
	operand, ok := arg.Value.(*syntax.Variable)
	if !ok || operand.NameExpr != nil || syntax.Superglobal(operand.Name) {
		return false, nil
	}
	if family == "string" {
		if !ctx.Types().Native().TypeOf(operand).OnlyOf("string") {
			return false, nil
		}
	} else if !ctx.Types().Native().TypeOf(operand).IsArrayLike() {
		return false, nil
	}
	if family == "aggregate" {
		values := NativeArray(ctx, operand)
		if values == nil || name != "array_sum" && len(values.Items) == 0 {
			return false, nil
		}
		for _, item := range values.Items {
			if item == nil || item.ByRef || item.Unpack || !ctx.Types().Native().TypeOf(item.Value).OnlyOf("int") {
				return false, nil
			}
		}
	}
	var loop syntax.Node
	for p := call.Parent(); p != nil && !syntax.IsVariableScope(p); p = p.Parent() {
		if assignment, ok := p.(*syntax.Assign); ok && assignment.Op.Kind == syntax.TCoalesceEqual {
			return false, nil
		}
		if isInvariantLoop(p) {
			switch x := p.(type) {
			case *syntax.Foreach:
				if x.Expr.Span().Contains(call.Span()) {
					continue
				}
			case *syntax.For:
				initial := false
				for _, expr := range x.Init {
					if expr.Span().Contains(call.Span()) {
						initial = true
					}
				}
				if initial {
					continue
				}
			}
			loop = p
			break
		}
	}
	if loop == nil {
		return false, nil
	}
	valueContext := invariantResultByValue(ctx, call, loop)
	if !LoopInvariantLocal(ctx, loop, operand, mode) {
		return false, nil
	}
	stmt := loop.(syntax.Stmt)
	if _, _, ok := astquery.StmtList(ctx.File, stmt); !ok {
		return true, nil
	}
	if !ctx.PHP.AtLeast(phpversion.PHP80) {
		return true, nil
	}
	if !valueContext {
		return true, nil
	}
	cache := fmt.Sprintf("$__custosInvariant%d", call.Span().Start)
	names := ctx.Shared(loopCacheNamesKey{syntax.EnclosingVariableScopeIn(ctx.File, loop)}, func() any {
		names := map[string]bool{}
		// The completed file barrier already bounded all nested nodes.
		syntax.Inspect(syntax.EnclosingVariableScopeIn(ctx.File, loop), func(n syntax.Node) bool {
			if v, ok := n.(*syntax.Variable); ok {
				names["$"+v.Name] = true
			}
			return true
		})
		return names
	}).(map[string]bool)
	used := names[cache]
	if used {
		return true, nil
	}
	indent := astquery.LineIndent(ctx.File.Src, loop.Span().Start)
	original := string(ctx.File.Src[call.Span().Start:call.Span().End])
	edits := []diagnostic.TextEdit{{Span: syntax.Span{Start: loop.Span().Start, End: loop.Span().Start}, NewText: cache + " = null;\n" + indent}, {Span: call.Span(), NewText: "(" + cache + " ??= " + original + ")"}, {Span: syntax.Span{Start: loop.Span().End, End: loop.Span().End}, NewText: "\n" + indent + "unset(" + cache + ");"}}
	return true, []diagnostic.Fix{{Title: "Cache the invariant computation lazily", Risky: true, Edits: func() []diagnostic.TextEdit { return edits }}}
}

type loopCacheNamesKey struct{ scope syntax.Node }

// The dedicated key-membership optimization owns this operation.
func invariantKeyMembership(ctx *analysis.Context, call *syntax.FuncCall) bool {
	a, ok := call.Parent().(*syntax.Arg)
	if !ok {
		return false
	}
	list := a.Parent().(*syntax.ArgList)
	outer, ok := list.Parent().(*syntax.FuncCall)
	if !ok || NativeBuiltinName(ctx, outer) != "in_array" || len(list.Args) != 3 || list.Args[1] != a {
		return false
	}
	strict, ok := list.Args[2].(*syntax.Arg)
	if !ok || strict.Name != nil || strict.Unpack || strict.ByRef {
		return false
	}
	truth, ok := strict.Value.(*syntax.ConstFetch)
	return ok && strings.EqualFold(truth.Name.Value, "true")
}

// Function-return temporaries have special reference semantics in PHP. A cache
// assignment expression cannot replace them in a writable argument context.
func invariantResultByValue(ctx *analysis.Context, call *syntax.FuncCall, loop syntax.Node) bool {
	for p := call.Parent(); p != nil && p != loop; p = p.Parent() {
		if a, ok := p.(*syntax.Arg); ok {
			list := a.Parent().(*syntax.ArgList)
			callee, known := ResolveCallee(ctx, list.Parent())
			if !known {
				return false
			}
			for _, ref := range ReferenceArguments(list, callee.Params, true) {
				if ref.Argument == a {
					return false
				}
			}
		}
		if a, ok := p.(*syntax.Assign); ok && a.ByRef {
			return false
		}
	}
	return true
}
