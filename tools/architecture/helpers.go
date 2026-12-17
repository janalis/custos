package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/scanner"
	"go/token"
	"strconv"
	"strings"
)

// sharedShapes are rule-local helpers that once were copied into many rule
// packages, each named after the shared helper that replaced it (package and
// function joined by an underscore). A rule function with the same shape,
// whatever its local names, is a new copy.
const sharedShapes = `package shapes

func astquery_BareVariableName(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func astquery_BareVariableName(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok && v.NameExpr == nil {
		return v.Name
	}
	return ""
}

func astquery_BareVariableName(n syntax.Node) string {
	if v, ok := n.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func astquery_SoleStatement(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func astquery_SoleStatement(s syntax.Stmt) syntax.Stmt {
	body := statements(s)
	if len(body) == 1 {
		return body[0]
	}
	return nil
}

func astquery_SoleStatement(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func astquery_StatementList(s syntax.Stmt) []syntax.Stmt {
	if block, ok := s.(*syntax.Block); ok {
		return block.Stmts
	}
	return []syntax.Stmt{s}
}

func astquery_PlainAssignStmt(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func astquery_PlainAssignStmt(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.Op.Kind != syntax.TEqual || a.ByRef {
		return nil
	}
	return a
}

func astquery_PlainAssignStmt(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return assignment(st.Expr)
}

func astquery_PlainAssignStmt(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func astquery_PlainAssignStmt(s syntax.Stmt) *syntax.Assign {
	statement, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	assign, ok := statement.Expr.(*syntax.Assign)
	if !ok || assign.ByRef || assign.Op.Kind != syntax.TEqual {
		return nil
	}
	return assign
}

func astquery_PlainAssign(e syntax.Expr) *syntax.Assign {
	a, ok := e.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func semanticquery_GlobalCallArgs(ctx *analysis.Context, e syntax.Expr, name string, n int) []syntax.Expr {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return nil
	}
	call, _ = semanticquery.GlobalCall(ctx, call, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != n {
		return nil
	}
	out := make([]syntax.Expr, 0, n)
	for _, packed := range call.Args.Args {
		a, ok := packed.(*syntax.Arg)
		if !ok || a.Name != nil || a.Unpack || a.ByRef {
			return nil
		}
		out = append(out, a.Value)
	}
	return out
}

func semanticquery_GlobalCallArgs(ctx *analysis.Context, e syntax.Expr, name string, count int) []syntax.Expr {
	call, _ := semanticquery.GlobalCall(ctx, e, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != count {
		return nil
	}
	args := make([]syntax.Expr, count)
	for index, written := range call.Args.Args {
		arg, ok := written.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.ByRef || arg.Unpack {
			return nil
		}
		args[index] = arg.Value
	}
	return args
}

func semanticquery_GlobalCallArgs(ctx *analysis.Context, e syntax.Expr, name string, count int) []syntax.Expr {
	call, _ := semanticquery.GlobalCall(ctx, e, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != count {
		return nil
	}
	args := make([]syntax.Expr, count)
	for index, written := range call.Args.Args {
		arg, ok := written.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || arg.Value == nil {
			return nil
		}
		args[index] = arg.Value
	}
	return args
}

func astquery_LiteralIndex(e syntax.Expr, query, raw string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || variable(dim.Var) != query {
		return false
	}
	index, ok := dim.Dim.(*syntax.Literal)
	return ok && index.LitKind == syntax.LitInt && index.Raw == raw
}

func astquery_AppendTarget(e syntax.Expr, name string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && fetch.Dim == nil && astquery.BareVariableName(fetch.Var) == name
}

func astquery_FunctionParts(n syntax.Node) (*syntax.Block, []*syntax.Param, bool) {
	switch fn := n.(type) {
	case *syntax.Function:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Method:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Closure:
		return fn.Body, fn.Params, fn.ByRef
	}
	return nil, nil, true
}

func astquery_DeclaresTicks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(string(file.Src[item.Key.Span().Start:item.Key.Span().End]), "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

func astquery_DeclaresTicks(file *syntax.File) bool {
	found := false
	syntax.Inspect(file, func(n syntax.Node) bool {
		if d, ok := n.(*syntax.Declare); ok {
			for _, item := range d.Items {
				if item != nil && item.Key != nil && strings.EqualFold(string(file.Src[item.Key.Span().Start:item.Key.Span().End]), "ticks") {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

func astquery_DeclaresTicks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}
func astquery_DeclaresTicks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

func astquery_ObservableSource(file *syntax.File) bool {
	return file.Memo(observableSourceKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if magic, ok := n.(*syntax.MagicConst); ok && magic.Token.Kind == syntax.TLine {
				found = true
			}
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

func astquery_ObservableSource(file *syntax.File) bool {
	return file.Memo(observableSourceKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if magic, ok := n.(*syntax.MagicConst); ok && magic.Token.Kind == syntax.TLine {
				found = true
			}
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(string(file.Src[item.Key.Span().Start:item.Key.Span().End]), "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}
func astquery_IntLiteral(e syntax.Expr, raw string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == raw
}

func astquery_IntLiteral(n syntax.Node, raw string) bool {
	v, ok := n.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == raw
}

func astquery_OrdinaryLocalName(name string) bool {
	return name == "" || name == "this" || syntax.Superglobal(name)
}

func astquery_OrdinaryLocalName(name string) bool {
	return name != "" && name != "this" && !syntax.Superglobal(name)
}

func astquery_LiteralIndex(e syntax.Expr, name, raw string) bool {
	d, ok := e.(*syntax.ArrayDimFetch)
	if !ok || d.Curly || astquery.BareVariableName(d.Var) != name {
		return false
	}
	i, ok := d.Dim.(*syntax.Literal)
	return ok && i.LitKind == syntax.LitInt && i.Raw == raw
}

func astquery_LiteralIndex(e syntax.Expr, name, raw string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && astquery.BareVariableName(fetch.Var) == name && integer(fetch.Dim, raw)
}

func astquery_LiteralIndex(e syntax.Expr, name, raw string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && astquery.BareVariableName(fetch.Var) == name && astquery.IntLiteral(fetch.Dim, raw)
}

func astquery_VariableIndex(e syntax.Expr, name, index string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && astquery.BareVariableName(fetch.Var) == name && astquery.BareVariableName(fetch.Dim) == index
}

func astquery_CountingLoop(loop *syntax.For, limit, start string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return ""
	}
	if start == "" {
		if !integer(init.Value, "0") {
			return ""
		}
	} else if astquery.BareVariableName(init.Value) != start {
		return ""
	}
	index := astquery.BareVariableName(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TLess || astquery.BareVariableName(cond.Left) != index || astquery.BareVariableName(cond.Right) != limit {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != index {
		return ""
	}
	return index
}

func astquery_CountingLoop(loop *syntax.For, limit, start string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return ""
	}
	if start == "" {
		if !astquery.IntLiteral(init.Value, "0") {
			return ""
		}
	} else if astquery.BareVariableName(init.Value) != start {
		return ""
	}
	index := astquery.BareVariableName(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TLess || astquery.BareVariableName(cond.Left) != index || astquery.BareVariableName(cond.Right) != limit {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != index {
		return ""
	}
	return index
}

func astquery_InclusiveWidth(e syntax.Expr, last, first string) bool {
	sum, ok := e.(*syntax.Binary)
	if !ok || sum.Op.Kind != syntax.TPlus || !integer(sum.Right, "1") {
		return false
	}
	difference, ok := sum.Left.(*syntax.Binary)
	return ok && difference.Op.Kind == syntax.TMinus && astquery.BareVariableName(difference.Left) == last && astquery.BareVariableName(difference.Right) == first
}

func astquery_InclusiveWidth(e syntax.Expr, last, first string) bool {
	sum, ok := e.(*syntax.Binary)
	if !ok || sum.Op.Kind != syntax.TPlus || !astquery.IntLiteral(sum.Right, "1") {
		return false
	}
	difference, ok := sum.Left.(*syntax.Binary)
	return ok && difference.Op.Kind == syntax.TMinus && astquery.BareVariableName(difference.Left) == last && astquery.BareVariableName(difference.Right) == first
}

func astquery_EnclosingForeach(n syntax.Node) *syntax.Foreach {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		if loop, ok := p.(*syntax.Foreach); ok {
			return loop
		}
	}
	return nil
}

func astquery_InsideConditional(n syntax.Node) bool {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		switch p.(type) {
		case *syntax.If, *syntax.ElseIf, *syntax.Else, *syntax.Case:
			return true
		}
	}
	return false
}

func semanticquery_WrittenConst(ctx *analysis.Context, e syntax.Expr, name string) bool {
	constant, ok := e.(*syntax.ConstFetch)
	return ok && strings.EqualFold(ctx.Text(constant), name)
}

func semanticquery_ArrayInputCallable(ctx *analysis.Context, n syntax.Node) (*syntax.Block, *syntax.Param) {
	if !ctx.PHP.AtLeast(phpversion.PHP80) {
		return nil, nil
	}
	switch fn := n.(type) {
	case *syntax.Function:
		if fn.ByRef {
			return nil, nil
		}
	case *syntax.Method:
		if fn.ByRef {
			return nil, nil
		}
	case *syntax.Closure:
		if fn.ByRef {
			return nil, nil
		}
		for _, capture := range fn.Uses {
			if capture.ByRef {
				return nil, nil
			}
		}
	default:
		return nil, nil
	}
	body := syntax.FuncLikeBody(n)
	params := syntax.FuncLikeParams(n)
	if body == nil || len(body.Stmts) != 4 || len(params) != 1 {
		return nil, nil
	}
	p := params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(ctx.Text(p.Type), "array") {
		return nil, nil
	}
	return body, p
}

func semanticquery_RewritableRoles(ctx *analysis.Context, n syntax.Node, body *syntax.Block, loop *syntax.For, p *syntax.Param, roles []string) bool {
	names := map[string]bool{}
	for _, name := range roles {
		if name == "" || name == "this" || syntax.Superglobal(name) || names[name] {
			return false
		}
		names[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && names[capture.Var.Name] {
				return false
			}
		}
	}
	return semanticquery.LoopLocalUnmodifiedExcept(ctx, loop, p.Var, nil) && !astquery.HasComment(ctx.File, body.Span())
}

func semanticquery_RewritableRoles(ctx *analysis.Context, n syntax.Node, body *syntax.Block, loop *syntax.For, p *syntax.Param, roles []string) bool {
	names := map[string]bool{}
	for _, name := range roles {
		if !astquery.OrdinaryLocalName(name) || names[name] {
			return false
		}
		names[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && names[capture.Var.Name] {
				return false
			}
		}
	}
	return semanticquery.LoopLocalUnmodifiedExcept(ctx, loop, p.Var, nil) && !astquery.HasComment(ctx.File, body.Span())
}
func astquery_CountingHeader(loop *syntax.For, index, bound string) bool {
	if len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return false
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || astquery.BareVariableName(condition.Left) != index || astquery.BareVariableName(condition.Right) != bound {
		return false
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	return ok && step.Op.Kind == syntax.TInc && astquery.BareVariableName(step.Var) == index
}
func astquery_NextIndex(e syntax.Expr, start string) bool {
	sum, ok := e.(*syntax.Binary)
	return ok && sum.Op.Kind == syntax.TPlus && astquery.BareVariableName(sum.Left) == start && astquery.IntLiteral(sum.Right, "1")
}
func astquery_CountingLoopAfter(loop *syntax.For, limit, start string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return ""
	}
	if start == "" {
		if !astquery.IntLiteral(init.Value, "0") {
			return ""
		}
	} else if !nextIndex(init.Value, start) {
		return ""
	}
	index := astquery.BareVariableName(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TLess || astquery.BareVariableName(cond.Left) != index || astquery.BareVariableName(cond.Right) != limit {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != index {
		return ""
	}
	return index
}
func astquery_PlainAssignStmt(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return astquery.PlainAssign(st.Expr)
}
func astquery_EndsInRejection(body syntax.Stmt) bool {
	statements, ok := astquery.BlockStmts(body)
	if !ok || len(statements) == 0 {
		return false
	}
	last := statements[len(statements)-1]
	if ret, ok := last.(*syntax.Return); ok {
		v, known := astquery.BoolConst(ret.Expr)
		return ret.Expr == nil || (known && !v)
	}
	s, ok := last.(*syntax.ExprStmt)
	if !ok {
		return false
	}
	_, ok = s.Expr.(*syntax.Throw)
	return ok
}
func astquery_StatementCall(st syntax.Stmt) (*syntax.FuncCall, bool) {
	e, ok := st.(*syntax.ExprStmt)
	if !ok {
		return nil, false
	}
	value := e.Expr
	if a, ok := value.(*syntax.Assign); ok && !a.ByRef && a.Op.Kind == syntax.TEqual {
		value = a.Value
	}
	call, ok := value.(*syntax.FuncCall)
	return call, ok
}
func astquery_EditFix(span syntax.Span, text string) diagnostic.Fix {
	return diagnostic.Fix{Title: message, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: span, NewText: text}} }}
}
func astquery_ShortCircuitOperator(k syntax.TokenKind) bool {
	switch k {
	case syntax.TBooleanAnd, syntax.TBooleanOr, syntax.TAnd, syntax.TOr, syntax.TCoalesce:
		return true
	}
	return false
}
func astquery_IsVariableNamed(e syntax.Expr, name string) bool {
	v, ok := e.(*syntax.Variable)
	return ok && v.NameExpr == nil && v.Name == name
}
func astquery_DimFetchBase(e syntax.Expr) syntax.Expr {
	for {
		d, ok := e.(*syntax.ArrayDimFetch)
		if !ok {
			return e
		}
		e = d.Var
	}
}
func astquery_NameByte(c byte) bool {
	return c == '_' || c >= 0x80 || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
func astquery_NameByte(c byte) bool {
	return c == '_' || c >= 0x80 || c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'z'
}
func astquery_IdentifierValue(n syntax.Expr) string {
	if id, ok := n.(*syntax.Identifier); ok {
		return id.Value
	}
	return ""
}
func semanticquery_NativeByteLength(ctx *analysis.Context, e syntax.Expr) (int64, bool) {
	if s, ok := semanticquery.NativeString(ctx, e); ok {
		return int64(len(s)), true
	}
	call, ok := semanticquery.NativeValue(ctx, e).(*syntax.FuncCall)
	if !ok {
		return 0, false
	}
	switch semanticquery.NativeBuiltinName(ctx, call) {
	case "random_bytes":
		n, ok := semanticquery.NativeInt(ctx, semanticquery.CallArgument(call.Args, 0, "length"))
		return n, ok && n > 0
	case "str_repeat":
		s, ok := semanticquery.NativeString(ctx, semanticquery.CallArgument(call.Args, 0, "string"))
		n, known := semanticquery.NativeInt(ctx, semanticquery.CallArgument(call.Args, 1, "times"))
		if ok && known && n >= 0 && n <= 1048576 {
			return int64(len(s)) * n, true
		}
	}
	return 0, false
}
func semanticquery_NativeNumber(ctx *analysis.Context, e syntax.Expr) (float64, bool) {
	if n, ok := semanticquery.NativeInt(ctx, e); ok {
		return float64(n), true
	}
	value := semanticquery.NativeValue(ctx, e)
	sign := 1.0
	if u, ok := value.(*syntax.Unary); ok {
		if u.Op.Kind != syntax.TMinus && u.Op.Kind != syntax.TPlus {
			return 0, false
		}
		if u.Op.Kind == syntax.TMinus {
			sign = -1
		}
		value = syntax.UnwrapParens(u.Expr)
	}
	lit, ok := value.(*syntax.Literal)
	if !ok || lit.LitKind != syntax.LitFloat {
		return 0, false
	}
	n, err := strconv.ParseFloat(strings.ReplaceAll(lit.Raw, "_", ""), 64)
	return sign * n, err == nil
}
func semanticquery_ParseStrPairs(text string) (map[string]string, bool) {
	pairs := map[string]string{}
	for _, part := range strings.Split(text, "&") {
		pieces := strings.SplitN(part, "=", 2)
		if len(pieces) != 2 {
			return nil, false
		}
		key, err := url.QueryUnescape(pieces[0])
		if err != nil || strings.ContainsAny(key, "[]\x00") || strings.TrimLeft(key, " \t\r\n") != key {
			return nil, false
		}
		normalized := strings.NewReplacer(".", "_", " ", "_").Replace(key)
		if _, duplicate := pairs[normalized]; duplicate {
			return nil, false
		}
		value, err := url.QueryUnescape(pieces[1])
		if err != nil {
			return nil, false
		}
		pairs[normalized] = value
	}
	return pairs, true
}
func semanticquery_PriorRegexMatch(ctx *analysis.Context, at syntax.Node, variable *syntax.Variable, name string) *syntax.FuncCall {
	prior := flowquery.NativePriorStatements(ctx.File, at)
	if len(prior) == 0 {
		return nil
	}
	st, ok := prior[len(prior)-1].(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	c, ok := st.Expr.(*syntax.FuncCall)
	if !ok || !semanticquery.NativeBuiltin(ctx, c, name) {
		return nil
	}
	output, ok := semanticquery.CallArgument(c.Args, 2, "matches").(*syntax.Variable)
	if !ok || output.Name != variable.Name {
		return nil
	}
	return c
}
func semanticquery_RequestKey(ctx *analysis.Context, e syntax.Expr) (string, bool) {
	x, ok := semanticquery.NativeValue(ctx, e).(*syntax.ArrayDimFetch)
	if !ok {
		return "", false
	}
	v, ok := x.Var.(*syntax.Variable)
	if !ok {
		return "", false
	}
	switch v.Name {
	case "_GET", "_POST", "_REQUEST", "_COOKIE", "_SERVER":
	default:
		return "", false
	}
	if !semanticquery.NativeRequestUnwritten(ctx, x) {
		return "", false
	}
	key, known := semanticquery.NativeString(ctx, x.Dim)
	return key, known
}
func semanticquery_ArgAtBindsByRef(ctx *analysis.Context, list *syntax.ArgList, i int) bool {
	callee, _ := semanticquery.ResolveCallee(ctx, list.Parent())
	params := callee.Params
	if name := list.Args[i].(*syntax.Arg).Name; name != nil {
		for _, p := range params {
			if p.ByRef && strings.EqualFold(strings.TrimPrefix(p.Name, "$"), name.Value) {
				return true
			}
		}
		return false
	}
	if i >= len(params) {
		i = len(params) - 1
		if i < 0 || !params[i].Variadic {
			return false
		}
	}
	return params[i].ByRef
}
func semanticquery_FiberStartedBefore(ctx *analysis.Context, c *syntax.MethodCall) bool {
	return len(semanticquery.EarlierMethodCalls(ctx, c, c.Var, "Fiber", "start")) > 0
}
func semanticquery_SameLocalObject(ctx *analysis.Context, a, b syntax.Expr) bool {
	return semanticquery.SameLocalObject(ctx, a, b)
}
`

// spanSourceSlice reports whether node slices a file's source over one
// node's span, `….File.Src[n.Span().Start:n.Span().End]` or
// `f.Src[n.Span().Start:n.Span().End]` (a local file or the context), which
// analysis.Context.Text already returns (safely, and "" for a nil node).
func spanSourceSlice(node ast.Node) bool {
	slice, ok := node.(*ast.SliceExpr)
	if !ok || slice.Slice3 {
		return false
	}
	src, ok := slice.X.(*ast.SelectorExpr)
	if !ok || src.Sel.Name != "Src" {
		return false
	}
	switch owner := src.X.(type) {
	case *ast.Ident:
	case *ast.SelectorExpr:
		if owner.Sel.Name != "File" {
			return false
		}
	default:
		return false
	}
	low, high := spanBound(slice.Low, "Start"), spanBound(slice.High, "End")
	return low != "" && low == high
}

// oneEditFix reports whether node writes out a diagnostic.Fix of one text
// edit, with no field but Title, Risky and Edits, which the astquery
// EditFix family builds.
func oneEditFix(node ast.Node) bool {
	lit, ok := node.(*ast.CompositeLit)
	if !ok {
		return false
	}
	typ, ok := lit.Type.(*ast.SelectorExpr)
	if !ok || typ.Sel.Name != "Fix" {
		return false
	}
	if pkg, ok := typ.X.(*ast.Ident); !ok || pkg.Name != "diagnostic" {
		return false
	}
	one := false
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		switch kv.Key.(*ast.Ident).Name {
		case "Title", "Risky":
		case "Edits":
			fn, ok := kv.Value.(*ast.FuncLit)
			if !ok || len(fn.Body.List) != 1 {
				return false
			}
			ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				return false
			}
			edits, ok := ret.Results[0].(*ast.CompositeLit)
			one = ok && len(edits.Elts) == 1
		default:
			return false
		}
	}
	return one
}

// spanBound renders the receiver of `x.Span().field`, "" for anything else.
func spanBound(e ast.Expr, field string) string {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != field {
		return ""
	}
	call, ok := sel.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return ""
	}
	span, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || span.Sel.Name != "Span" {
		return ""
	}
	var out bytes.Buffer
	_ = printer.Fprint(&out, token.NewFileSet(), span.X)
	return out.String()
}

// copiedShapes maps the canonical form of each shared shape to the helper
// to call instead.
var copiedShapes = func() map[string]string {
	fset := token.NewFileSet()
	// TestSharedShapes checks that every shape parses.
	file, _ := parser.ParseFile(fset, "shapes.go", sharedShapes, 0)
	shapes := map[string]string{}
	for _, decl := range file.Decls {
		fn := decl.(*ast.FuncDecl)
		shapes[canonicalFunc(fset, fn)] = strings.Replace(fn.Name.Name, "_", ".", 1)
	}
	return shapes
}()

// copiedHelper returns the shared helper fn is a copy of, "" when none.
func copiedHelper(fset *token.FileSet, fn *ast.FuncDecl) string {
	if fn.Recv != nil || fn.Body == nil {
		return ""
	}
	return copiedShapes[canonicalFunc(fset, fn)]
}

// canonicalFunc renders fn without its name or comments, with the names it
// declares (parameters, results, locals and memo key types) renamed in order of first
// appearance, so that copies differing only in those names compare equal.
func canonicalFunc(fset *token.FileSet, fn *ast.FuncDecl) string {
	local := map[string]bool{}
	declare := func(ids ...*ast.Ident) {
		for _, id := range ids {
			local[id.Name] = true
		}
	}
	for _, list := range []*ast.FieldList{fn.Type.Params, fn.Type.Results} {
		if list != nil {
			for _, field := range list.List {
				declare(field.Names...)
			}
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, lhs := range n.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						declare(id)
					}
				}
			}
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE {
				for _, e := range []ast.Expr{n.Key, n.Value} {
					if id, ok := e.(*ast.Ident); ok {
						declare(id)
					}
				}
			}
		case *ast.ValueSpec:
			declare(n.Names...)
		case *ast.CallExpr:
			// Each copy declares its own memo key type: Memo(key{}, …).
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Memo" && len(n.Args) > 0 {
				if lit, ok := n.Args[0].(*ast.CompositeLit); ok {
					if id, ok := lit.Type.(*ast.Ident); ok {
						declare(id)
					}
				}
			}
		}
		return true
	})
	var src bytes.Buffer
	_ = printer.Fprint(&src, fset, fn.Type)
	src.WriteByte(' ')
	_ = printer.Fprint(&src, fset, fn.Body)
	var s scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, src.Len())
	s.Init(file, src.Bytes(), nil, 0)
	renamed := map[string]string{}
	var out strings.Builder
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.IDENT && local[lit] && lit != "_" {
			if renamed[lit] == "" {
				renamed[lit] = "v" + strconv.Itoa(len(renamed))
			}
			lit = renamed[lit]
		}
		if lit == "" {
			lit = tok.String()
		}
		out.WriteString(lit)
		out.WriteByte(' ')
	}
	return out.String()
}
