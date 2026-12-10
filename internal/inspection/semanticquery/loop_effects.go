package semanticquery

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// LoopStability distinguishes immutable content from stable key order.
type LoopStability uint8

const (
	// LoopContentStable rejects every write to the operand or its contents.
	LoopContentStable LoopStability = iota
	// LoopKeysStable permits certified replacement of existing array values.
	LoopKeysStable
)

// LoopEffects is an immutable bounded lexical summary. Complete is false when
// unsupported syntax or exhausted work prevents any stability proof.
type LoopEffects struct {
	Complete bool
	loop     syntax.Node
	scope    syntax.Node
	events   []loopEffect
	shared   map[string]bool
	sharedAt map[string]uint32
	fresh    map[string]bool
	wild     bool
}
type (
	loopEffect struct {
		node     syntax.Node
		root     string
		target   syntax.Expr
		opaque   bool
		argument bool
	}
	loopEffectsKey      struct{ loop syntax.Node }
	loopScopeEffectsKey struct{ scope syntax.Node }
	loopQueryKey        struct {
		loop    syntax.Node
		name    string
		mode    LoopStability
		allowed syntax.Node
	}
	loopFileBarrierKey struct{}
)

const loopEffectBudget = 8192

// LoopEffectSummary memoizes effects for one loop in the current analysis.
// Semantic answers never survive a changed index or analysis context.
func LoopEffectSummary(ctx *analysis.Context, loop syntax.Node) *LoopEffects {
	return ctx.Shared(loopEffectsKey{loop}, func() any { return buildLoopEffects(ctx, loop) }).(*LoopEffects)
}

// LoopInvariantLocal proves stability of a plain local during every loop path.
func LoopInvariantLocal(ctx *analysis.Context, loop syntax.Node, operand syntax.Expr, mode LoopStability) bool {
	return LoopInvariantLocalExcept(ctx, loop, operand, mode, nil)
}

// LoopInvariantLocalExcept excludes the candidate's own effects. Explicit
// writes inside call arguments and scope-wide alias barriers are never ignored.
func LoopInvariantLocalExcept(ctx *analysis.Context, loop syntax.Node, operand syntax.Expr, mode LoopStability, allowed syntax.Node) bool {
	v, ok := syntax.UnwrapParens(operand).(*syntax.Variable)
	if !ok || v.Name == "" || v.NameExpr != nil || syntax.Superglobal(v.Name) {
		return false
	}
	return ctx.Shared(loopQueryKey{loop, v.Name, mode, allowed}, func() any { return loopRootStable(ctx, loop, v.Name, mode, allowed) }).(bool)
}

func loopRootStable(ctx *analysis.Context, loop syntax.Node, name string, mode LoopStability, allowed syntax.Node) bool {
	summary := LoopEffectSummary(ctx, loop)
	if !summary.Complete || summary.wild || summary.shared[name] {
		return false
	}
	for _, effect := range summary.events {
		if !loop.Span().Contains(effect.node.Span()) {
			continue
		}
		if allowed != nil && !effect.argument && (effect.node == allowed || isInvariantLoop(allowed) && allowed.Span().Contains(effect.node.Span())) {
			continue
		}
		if effect.opaque {
			if mode == LoopContentStable || !summary.fresh[name] {
				return false
			}
			continue
		}
		if effect.root != name {
			continue
		}
		if mode == LoopKeysStable && existingKeyWrite(ctx, summary, effect) {
			continue
		}
		return false
	}
	return true
}

// LoopLocalUnmodifiedExcept proves the absence of aliases and lexical writes,
// without certifying unrelated call effects. It is for diagnostics, not fixes.
func LoopLocalUnmodifiedExcept(ctx *analysis.Context, loop syntax.Node, operand syntax.Expr, allowed syntax.Node) bool {
	v, ok := syntax.UnwrapParens(operand).(*syntax.Variable)
	if !ok || v.Name == "" || v.NameExpr != nil || syntax.Superglobal(v.Name) {
		return false
	}
	summary := LoopEffectSummary(ctx, loop)
	if !summary.Complete || summary.wild || summary.shared[v.Name] {
		return false
	}
	for _, effect := range summary.events {
		if effect.opaque || !loop.Span().Contains(effect.node.Span()) || effect.root != v.Name {
			continue
		}
		if allowed != nil && effect.node == allowed && !effect.argument {
			continue
		}
		return false
	}
	return true
}

func isInvariantLoop(node syntax.Node) bool {
	switch node.(type) {
	case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
		return true
	}
	return false
}

func loopRoot(e syntax.Expr) string {
	for {
		switch x := syntax.UnwrapParens(e).(type) {
		case *syntax.Variable:
			if x.NameExpr == nil {
				return x.Name
			}
			return ""
		case *syntax.ArrayDimFetch:
			e = x.Var
		case *syntax.PropertyFetch:
			e = x.Var
		default:
			return ""
		}
	}
}

func loopArgument(node syntax.Node) bool {
	for p := node.Parent(); p != nil && !syntax.IsVariableScope(p); p = p.Parent() {
		if _, ok := p.(*syntax.Arg); ok {
			return true
		}
	}
	return false
}

func buildLoopEffects(ctx *analysis.Context, loop syntax.Node) *LoopEffects {
	scope := syntax.EnclosingVariableScopeIn(ctx.File, loop)
	if !isInvariantLoop(loop) || scope == nil {
		return &LoopEffects{}
	}
	base := ctx.Shared(loopScopeEffectsKey{scope}, func() any { return buildLoopScopeEffects(ctx, scope) }).(*LoopEffects)
	out := &LoopEffects{Complete: base.Complete, loop: loop, scope: scope, shared: base.shared, sharedAt: base.sharedAt, events: base.events, fresh: map[string]bool{}, wild: base.wild}
	for _, event := range out.events {
		if event.node.Span().End >= loop.Span().Start {
			continue
		}
		assign, ok := event.node.(*syntax.Assign)
		if !ok {
			continue
		}
		v, ok := assign.Var.(*syntax.Variable)
		if !ok {
			continue
		}
		_, array := assign.Value.(*syntax.Array)
		out.fresh[v.Name] = !assign.ByRef && assign.Op.Kind == syntax.TEqual && array && NativeDominates(assign, loop)
	}
	return out
}

func buildLoopScopeEffects(ctx *analysis.Context, scope syntax.Node) *LoopEffects {
	out := &LoopEffects{Complete: true, scope: scope, shared: map[string]bool{}, sharedAt: map[string]uint32{}}
	out.wild = ctx.Shared(loopFileBarrierKey{}, func() any {
		blocked := false
		work := loopEffectBudget
		syntax.Inspect(ctx.File, func(node syntax.Node) bool {
			work--
			if work < 0 {
				blocked = true
				return false
			}
			if magic, ok := node.(*syntax.MagicConst); ok && magic.Token.Kind == syntax.TLine {
				blocked = true
			}
			if decl, ok := node.(*syntax.Declare); ok {
				for _, item := range decl.Items {
					if item != nil && item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						blocked = true
					}
				}
			}
			return !blocked
		})
		return blocked
	}).(bool)
	switch scope := scope.(type) {
	case *syntax.Function:
		out.wild = out.wild || scope.ByRef
	case *syntax.Method:
		out.wild = out.wild || scope.ByRef
	case *syntax.Closure:
		out.wild = out.wild || scope.ByRef
	case *syntax.ArrowFunction:
		out.wild = out.wild || scope.ByRef
	case *syntax.PropertyHook:
		out.wild = out.wild || scope.ByRef
	}

	budget := loopEffectBudget
	share := func(e syntax.Expr) {
		if root := loopRoot(e); root != "" {
			if !out.shared[root] || e.Span().Start < out.sharedAt[root] {
				out.sharedAt[root] = e.Span().Start
			}
			out.shared[root] = true
		}
	}
	write := func(node syntax.Node, e syntax.Expr) {
		if e == nil {
			return
		}
		root := loopRoot(e)
		if root == "" {
			out.wild = true
			return
		}
		out.events = append(out.events, loopEffect{node: node, root: root, target: e, argument: loopArgument(node)})
	}
	for _, p := range syntax.FuncLikeParams(out.scope) {
		if p.ByRef {
			share(p.Var)
		}
	}
	if closure, ok := out.scope.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef {
				share(use.Var)
			}
		}
	}
	syntax.Inspect(out.scope, func(node syntax.Node) bool {
		budget--
		if budget < 0 {
			out.Complete = false
			return false
		}
		if node != out.scope && syntax.IsVariableScope(node) {
			if closure, ok := node.(*syntax.Closure); ok {
				for _, use := range closure.Uses {
					if use.ByRef {
						share(use.Var)
					}
				}
			}
			return false
		}
		switch x := node.(type) {
		case *syntax.Assign:
			write(x, x.Var)
			if x.ByRef {
				share(x.Var)
				share(x.Value)
			}
		case *syntax.IncDec:
			write(x, x.Var)
		case *syntax.Unset:
			for _, e := range x.Vars {
				write(x, e)
			}
		case *syntax.Foreach:
			write(x, x.Key)
			write(x, x.Value)
			if x.ByRef {
				share(x.Expr)
				share(x.Value)
			}
		case *syntax.Catch:
			if x.Var != nil {
				write(x, x.Var)
			}
		case *syntax.Global:
			for _, e := range x.Vars {
				share(e)
			}
		case *syntax.StaticVar:
			share(x.Var)
		case *syntax.ArrayItem:
			if x.ByRef {
				share(x.Value)
			}
		case *syntax.Variable:
			if x.NameExpr != nil || x.Name == "GLOBALS" {
				out.wild = true
			}
		case *syntax.Include, *syntax.Eval, *syntax.Goto, *syntax.Label:
			out.wild = true
		case *syntax.Declare:
			for _, item := range x.Items {
				if item != nil && item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
					out.wild = true
				}
			}
		case *syntax.FuncCall:
			name := NativeBuiltinName(ctx, x)
			switch name {
			case "get_defined_vars", "compact", "extract", "parse_str", "mb_parse_str":
				out.wild = true
			}
			if !loopPureCall(ctx, x, name) {
				out.events = append(out.events, loopEffect{node: x, opaque: true})
			}
			if x.Args != nil {
				callee, known := ResolveCallee(ctx, x)
				if !known {
					for _, e := range x.Args.Args {
						if arg, ok := e.(*syntax.Arg); ok {
							share(arg.Value)
						}
					}
				} else {
					for _, ref := range ReferenceArguments(x.Args, callee.Params, true) {
						write(x, ref.Argument.Value)
						if !loopNoEscapeReference(name) {
							share(ref.Argument.Value)
						}
					}
				}
			}
		case *syntax.MethodCall, *syntax.StaticCall, *syntax.New:
			out.events = append(out.events, loopEffect{node: node, opaque: true})
			syntax.Children(node, func(child syntax.Node) {
				if list, ok := child.(*syntax.ArgList); ok {
					callee, known := ResolveCallee(ctx, node)
					if !known {
						for _, e := range list.Args {
							if arg, ok := e.(*syntax.Arg); ok {
								share(arg.Value)
							}
						}
					} else {
						for _, ref := range ReferenceArguments(list, callee.Params, true) {
							write(node, ref.Argument.Value)
							share(ref.Argument.Value)
						}
					}
				}
			})
		case *syntax.Arg:
			if x.ByRef {
				share(x.Value)
			}
		}
		return true
	})
	return out
}

// existingKeyWrite requires both an array value replacement and an unchanged
// literal/local key from a dominating existence test through assignment
// evaluation. PHP may evaluate the RHS before selecting the target offset.
func existingKeyWrite(ctx *analysis.Context, summary *LoopEffects, effect loopEffect) bool {
	assign, ok := effect.node.(*syntax.Assign)
	if !ok || assign.ByRef {
		return false
	}
	fetch, ok := effect.target.(*syntax.ArrayDimFetch)
	if !ok || fetch.Dim == nil {
		return false
	}
	if _, ok := fetch.Var.(*syntax.Variable); !ok {
		return false
	}
	switch dim := fetch.Dim.(type) {
	case *syntax.Variable:
		if dim.NameExpr != nil {
			return false
		}
	case *syntax.Literal:
	default:
		return false
	}
	key := loopRoot(fetch.Dim)
	if key != "" && summary.shared[key] && summary.sharedAt[key] < summary.loop.Span().End {
		return false
	}
	for p := assign.Parent(); p != nil && p != summary.loop; p = p.Parent() {
		// A guard outside a nested cycle is not rechecked when a dynamic key
		// changes on a back edge, including a condition or foreach binding.
		if key != "" && isInvariantLoop(p) {
			break
		}
		branch, ok := p.(*syntax.If)
		if !ok {
			continue
		}
		truth := branch.Body.Span().Contains(assign.Span())
		if !keyCertificate(ctx, branch.Cond, fetch, truth) {
			continue
		}
		stable := true
		for _, event := range summary.events {
			if event.node.Span().Start >= branch.Cond.Span().End && event.node.Span().Start < assign.Span().End && event.root == key && key != "" {
				stable = false
			}
		}
		if stable {
			return true
		}
	}
	return false
}

func keyCertificate(ctx *analysis.Context, condition syntax.Expr, fetch *syntax.ArrayDimFetch, truth bool) bool {
	if call, ok := condition.(*syntax.FuncCall); ok && truth {
		native, _ := GlobalCall(ctx, call, "array_key_exists")
		if native != nil && native.Args != nil && len(native.Args.Args) == 2 {
			a, ok := native.Args.Args[0].(*syntax.Arg)
			b, bok := native.Args.Args[1].(*syntax.Arg)
			return ok && bok && a.Name == nil && b.Name == nil && !a.Unpack && !b.Unpack && !a.ByRef && !b.ByRef && astquery.Equivalent(ctx.File, a.Value, fetch.Dim) && astquery.Equivalent(ctx.File, b.Value, fetch.Var)
		}
	}
	if isset, ok := condition.(*syntax.Isset); ok && truth && len(isset.Vars) == 1 {
		return astquery.Equivalent(ctx.File, isset.Vars[0], fetch)
	}
	comparison, ok := condition.(*syntax.Binary)
	if !ok {
		return false
	}
	var other syntax.Expr
	if astquery.Equivalent(ctx.File, comparison.Left, fetch) {
		other = comparison.Right
	} else if astquery.Equivalent(ctx.File, comparison.Right, fetch) {
		other = comparison.Left
	} else {
		return false
	}
	if comparison.Op.Kind == syntax.TIsIdentical && truth || comparison.Op.Kind == syntax.TIsNotIdentical && !truth {
		return !syntax.IsNullConst(other) && literalKeyValue(other)
	}
	return comparison.Op.Kind == syntax.TIsNotIdentical && truth && syntax.IsNullConst(other) || comparison.Op.Kind == syntax.TIsIdentical && !truth && syntax.IsNullConst(other)
}

func literalKeyValue(e syntax.Expr) bool {
	if _, ok := e.(*syntax.Literal); ok {
		return true
	}
	if c, ok := e.(*syntax.ConstFetch); ok {
		return strings.EqualFold(c.Name.Value, "true") || strings.EqualFold(c.Name.Value, "false")
	}
	return false
}

func loopNoEscapeReference(name string) bool {
	switch name {
	case "sort", "rsort", "asort", "arsort", "ksort", "krsort", "array_pop", "array_shift", "array_push", "array_unshift", "array_splice", "reset", "next", "prev", "end", "current", "key", "shuffle":
		return true
	}
	return false
}

func loopPureCall(ctx *analysis.Context, call *syntax.FuncCall, name string) bool {
	if name == "in_array" && call.Args != nil && len(call.Args.Args) == 3 {
		for _, written := range call.Args.Args {
			arg, ok := written.(*syntax.Arg)
			if !ok || arg.Name != nil || arg.ByRef || arg.Unpack {
				return false
			}
		}
		strict := call.Args.Args[2].(*syntax.Arg)
		value, ok := strict.Value.(*syntax.ConstFetch)
		return ok && strings.EqualFold(value.Name.Value, "true")
	}

	switch name {
	case "is_int", "is_string", "is_bool", "is_float", "is_null", "is_array", "is_scalar", "gettype":
		return true
	}
	if name == "array_merge" && call.Args != nil && len(call.Args.Args) > 0 {
		for _, written := range call.Args.Args {
			arg, ok := written.(*syntax.Arg)
			if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || !ctx.Types().Native().TypeOf(arg.Value).IsArrayLike() {
				return false
			}
		}
		return true
	}
	if call.Args == nil || len(call.Args.Args) != 1 {
		return false
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.ByRef || arg.Unpack {
		return false
	}
	switch arg.Value.(type) {
	case *syntax.Variable, *syntax.Literal, *syntax.Array:
	default:
		return false
	}
	switch name {
	case "strrev", "str_rot13", "bin2hex", "strlen":
		return ctx.Types().Native().TypeOf(arg.Value).OnlyOf("string")
	case "array_keys", "array_values", "count", "sizeof":
		return ctx.Types().Native().TypeOf(arg.Value).IsArrayLike()
	case "array_sum", "min", "max":
		array := NativeArray(ctx, arg.Value)
		if array == nil || name != "array_sum" && len(array.Items) == 0 {
			return false
		}
		for _, item := range array.Items {
			if !ctx.Types().Native().TypeOf(item.Value).OnlyOf("int") {
				return false
			}
		}
		return true
	}
	return false
}
