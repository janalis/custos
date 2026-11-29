package repeatedsubstringsetscan

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func inspect(ctx *analysis.Context, n syntax.Node) (syntax.Node, []diagnostic.Fix) {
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
	if body == nil || len(body.Stmts) != 3 || len(params) != 2 {
		return nil, nil
	}
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(trieText(ctx, p.Type), "array") {
			return nil, nil
		}
	}
	input, patterns := params[0].Var.Name, params[1].Var.Name
	init := trieAssignment(body.Stmts[0])
	if init == nil {
		return nil, nil
	}
	out := trieVariable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || !ok || len(empty.Items) != 0 {
		return nil, nil
	}
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || trieVariable(outer.Expr) != input {
		return nil, nil
	}
	text := trieVariable(outer.Value)
	stmts := trieStatements(outer.Body)
	if len(stmts) != 3 {
		return nil, nil
	}
	flagInit := trieAssignment(stmts[0])
	if flagInit == nil || !trieBool(flagInit.Value, false) {
		return nil, nil
	}
	flag := trieVariable(flagInit.Var)
	inner, ok := stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || trieVariable(inner.Expr) != patterns {
		return nil, nil
	}
	pattern := trieVariable(inner.Value)
	tests := trieStatements(inner.Body)
	if len(tests) != 1 {
		return nil, nil
	}
	test, ok := tests[0].(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return nil, nil
	}
	builtin := "str_contains"
	call, _ := semanticquery.GlobalCall(ctx, test.Cond, builtin)
	if call == nil || call.Args == nil || len(call.Args.Args) != 2 {
		return nil, nil
	}
	for i, name := range []string{text, pattern} {
		arg, ok := call.Args.Args[i].(*syntax.Arg)
		if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || trieVariable(arg.Value) != name {
			return nil, nil
		}
	}
	matched := trieStatements(test.Body)
	if len(matched) != 2 {
		return nil, nil
	}
	mark := trieAssignment(matched[0])
	if mark == nil || trieVariable(mark.Var) != flag || !trieBool(mark.Value, true) {
		return nil, nil
	}
	stop, ok := matched[1].(*syntax.Break)
	if !ok || stop.Num != nil {
		return nil, nil
	}
	appendResult := trieAssignment(stmts[2])
	if appendResult == nil || trieVariable(appendResult.Value) != flag {
		return nil, nil
	}
	target, ok := appendResult.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Dim != nil || target.Curly || trieVariable(target.Var) != out {
		return nil, nil
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || trieVariable(ret.Expr) != out {
		return nil, nil
	}
	names := []string{input, patterns, out, text, pattern, flag}
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || name == "this" || syntax.Superglobal(name) || seen[name] {
			return nil, nil
		}
		seen[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && seen[capture.Var.Name] {
				return nil, nil
			}
		}
	}
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, outer, outer.Expr, nil) || !semanticquery.LoopLocalUnmodifiedExcept(ctx, outer, inner.Expr, nil) || astquery.HasComment(ctx.File, body.Span()) {
		return nil, nil
	}
	return outer, []diagnostic.Fix{automatonFix(ctx, n, body, input, patterns, out)}
}

func trieText(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func trieVariable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok && v.NameExpr == nil {
		return v.Name
	}
	return ""
}

func trieAssignment(s syntax.Stmt) *syntax.Assign {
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

func trieStatements(s syntax.Stmt) []syntax.Stmt {
	if block, ok := s.(*syntax.Block); ok {
		return block.Stmts
	}
	return []syntax.Stmt{s}
}

func trieBool(e syntax.Expr, want bool) bool {
	v, ok := e.(*syntax.ConstFetch)
	if !ok {
		return false
	}
	name := "false"
	if want {
		name = "true"
	}
	return strings.EqualFold(v.Name.Value, name)
}

func automatonFix(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, patterns, out string) diagnostic.Fix {
	used := ctx.Shared(nameInventoryKey{scope}, func() any {
		names := map[string]bool{}
		syntax.Inspect(scope, func(n syntax.Node) bool {
			if v, ok := n.(*syntax.Variable); ok {
				names["$"+v.Name] = true
			}
			return true
		})
		return names
	}).(map[string]bool)
	tails := []string{"Ok", "Key", "Value", "Edges", "Terminal", "Node", "Length", "Position", "Byte", "Next", "Match", "Failure", "Queue", "Head", "State"}
	prefix := ""
	for index := 0; ; index++ {
		prefix = fmt.Sprintf("$__custosSubstring%d_%d", body.Span().Start, index)
		free := true
		for _, tail := range tails {
			if used[prefix+tail] {
				free = false
				break
			}
		}
		if free {
			break
		}
	}
	cleanup := make([]string, 0, len(tails))
	for _, tail := range tails {
		cleanup = append(cleanup, prefix+tail)
	}
	clear := "unset(" + strings.Join(cleanup, ", ") + ");"
	source := trieText(ctx, body)
	template := `{
@P@Ok = \count(@INPUT@) >= 2 && \count(@PATTERNS@) >= 2;
if (@P@Ok) {
    foreach (@INPUT@ as @P@Key => @P@Value) {
        if (!\is_string(@P@Value) || \ReflectionReference::fromArrayElement(@INPUT@, @P@Key) !== null) {@P@Ok = false; break;}
    }
    unset(@P@Key, @P@Value);
}
if (@P@Ok) {
    foreach (@PATTERNS@ as @P@Key => @P@Value) {
        if (!\is_string(@P@Value) || \ReflectionReference::fromArrayElement(@PATTERNS@, @P@Key) !== null) {@P@Ok = false; break;}
    }
    unset(@P@Key, @P@Value);
}
if (@P@Ok) {
    @P@Edges = array(array());
    @P@Terminal = array(false);
    foreach (@PATTERNS@ as @P@Value) {
        @P@Node = 0;
        @P@Length = \strlen(@P@Value);
        for (@P@Position = 0; @P@Position < @P@Length; @P@Position++) {
            @P@Byte = \ord(@P@Value[@P@Position]);
            if (!isset(@P@Edges[@P@Node][@P@Byte])) {
                @P@Next = \count(@P@Edges);
                @P@Edges[@P@Node][@P@Byte] = @P@Next;
                @P@Edges[] = array();
                @P@Terminal[] = false;
            }
            @P@Node = @P@Edges[@P@Node][@P@Byte];
        }
        @P@Terminal[@P@Node] = true;
    }
    @P@Failure = array(0);
    @P@Queue = array();
    for (@P@Byte = 0; @P@Byte < 256; @P@Byte++) {
        if (isset(@P@Edges[0][@P@Byte])) {
            @P@Next = @P@Edges[0][@P@Byte];
            @P@Failure[@P@Next] = 0;
            @P@Terminal[@P@Next] = @P@Terminal[@P@Next] || @P@Terminal[0];
            @P@Queue[] = @P@Next;
        } else {
            @P@Edges[0][@P@Byte] = 0;
        }
    }
    for (@P@Head = 0; @P@Head < \count(@P@Queue); @P@Head++) {
        @P@Node = @P@Queue[@P@Head];
        @P@State = @P@Failure[@P@Node];
        for (@P@Byte = 0; @P@Byte < 256; @P@Byte++) {
            if (isset(@P@Edges[@P@Node][@P@Byte])) {
                @P@Next = @P@Edges[@P@Node][@P@Byte];
                @P@Failure[@P@Next] = @P@Edges[@P@State][@P@Byte];
                @P@Terminal[@P@Next] = @P@Terminal[@P@Next] || @P@Terminal[@P@Failure[@P@Next]];
                @P@Queue[] = @P@Next;
            } else {
                @P@Edges[@P@Node][@P@Byte] = @P@Edges[@P@State][@P@Byte];
            }
        }
    }
    @OUT@ = array();
    foreach (@INPUT@ as @P@Value) {
        @P@Node = 0;
        @P@Match = @P@Terminal[0];
        @P@Length = \strlen(@P@Value);
        for (@P@Position = 0; !@P@Match && @P@Position < @P@Length; @P@Position++) {
            @P@Byte = \ord(@P@Value[@P@Position]);
            @P@Node = @P@Edges[@P@Node][@P@Byte];
            @P@Match = @P@Terminal[@P@Node];
        }
        @OUT@[] = @P@Match;
    }
    @CLEAR@
    return @OUT@;
}
@CLEAR@
@FALLBACK@
}`
	replacement := strings.NewReplacer("@INPUT@", "$"+input, "@PATTERNS@", "$"+patterns, "@OUT@", "$"+out, "@P@", prefix, "@CLEAR@", clear, "@FALLBACK@", source[1:len(source)-1]).Replace(template)
	return diagnostic.Fix{Title: "Index substring patterns (eager validation and dense byte transitions)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
}

type nameInventoryKey struct{ scope syntax.Node }
