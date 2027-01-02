package printfscanfarguments

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/infer"
)

// printfScanfArguments checks printf/scanf format strings against the number
// of arguments passed.
type printfScanfArguments struct{}

func (printfScanfArguments) ID() string { return "PrintfScanfArguments" }
func (printfScanfArguments) Semantic()  {}
func (printfScanfArguments) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFuncCall}
}

var printfFormatPos = map[string]int{
	"printf": 0, "sprintf": 0, "fprintf": 1, "sscanf": 1, "fscanf": 1,
}

func (printfScanfArguments) Check(ctx *analysis.Context, n syntax.Node) {
	call := n.(*syntax.FuncCall)
	fname := ctx.GlobalFunctionName(call) // D1: case-insensitive, global function only
	pos, ok := printfFormatPos[fname]
	if !ok || len(call.Args.Args) < pos+1 {
		return
	}
	arg := call.Args.Args[pos].(*syntax.Arg) // placeholders never reach a rule: partial applications are not dispatched
	a := arg.Value

	// D2: every possible format must be a known literal (custos diverges).
	vals, complete := semanticquery.LocalValuesComplete(ctx.Types(), a)
	if !complete || len(vals) == 0 {
		return
	}
	scanf := fname == "sscanf" || fname == "fscanf"
	// D3–D6 per candidate; all candidates must agree (custos diverges).
	malformed, expected := false, -1
	for i, v := range vals {
		lit := printfLiteral(v)
		if lit == nil {
			return
		}
		bad, exp, ok := printfVerdict(lit, pos, scanf, ctx.PHP.AtLeast(phpversion.PHP80))
		if !ok || (i > 0 && (bad != malformed || exp != expected)) {
			return
		}
		malformed, expected = bad, exp
	}
	if malformed {
		ctx.ReportNode(a, "Fix the format string: it is malformed.")
		return
	}
	// D7
	args := call.Args.Args
	if len(args) == expected {
		return
	}
	if scanf && len(args) == 2 && printfUsedAsValue(call) { // D7a
		return
	}
	if last, ok := args[len(args)-1].(*syntax.Arg); ok && last.Unpack { // D7b
		return
	}
	// D7c (compound-assigned format variable) is subsumed by D2: value
	// discovery yields no complete value set for such a variable.
	ctx.ReportNode(call.Name, "Pass "+strconv.Itoa(expected)+" argument(s) in total: the format string requires that many.")
}

// printfVerdict applies D3–D6 to one candidate literal: whether the format
// is malformed and, if not, the expected argument count. ok is false when
// the format is unknown (interpolation) or empty. scanf selects the scanf
// grammar; php8 enables the printf additions of PHP 8.0.
func printfVerdict(lit syntax.Expr, pos int, scanf, php8 bool) (malformed bool, expected int, ok bool) {
	// D3: a format with interpolation is only known at run time.
	l, plainLit := lit.(*syntax.Literal)
	if !plainLit {
		return false, 0, false
	}
	content, _ := astquery.StringLiteralValue(l.Raw)
	content = strings.TrimSpace(content)
	if content == "" {
		return false, 0, false
	}
	parse := infer.ParseScanf
	if !scanf {
		parse = func(format string) (infer.ArgumentFormat, bool) { return infer.ParsePrintf(format, php8) }
	}
	format, ok := parse(content)
	if !ok { // D6
		return true, 0, true
	}
	return false, pos + 1 + format.Arguments(), true
}

// printfLiteral returns e when it is a quoted string literal.
func printfLiteral(e syntax.Expr) syntax.Expr {
	switch l := e.(type) {
	case *syntax.Literal:
		if l.LitKind == syntax.LitString && len(l.Raw) >= 2 && (l.Raw[0] == '\'' || l.Raw[0] == '"') {
			return l
		}
	case *syntax.InterpolatedString:
		if !l.Heredoc && !l.Backtick {
			return l
		}
	}
	return nil
}

// printfUsedAsValue implements D7a: custos accepts any use of the result
// as a value (`sscanf($t, $f) ?? []`, `return sscanf(…)`, an element of an
// array), not only assignments and arguments; a discarded call or one used
// as a truth value (`if (sscanf($s, '%d'))`, always a non-empty array) is
// still reported.
func printfUsedAsValue(call *syntax.FuncCall) bool {
	p, _ := astquery.ParentSkipParens(call)
	if _, discarded := p.(*syntax.ExprStmt); discarded {
		return false
	}
	return !astquery.IsLogicalOperand(call)
}
