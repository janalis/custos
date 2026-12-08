// Package validatedbooleanfalserejectedasinvalid implements the native ValidatedBooleanFalseRejectedAsInvalid inspection.
package validatedbooleanfalserejectedasinvalid

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Distinguish valid false from invalid boolean input."

const (
	filterValidateBool = 258
	// Flags that change the meaning or shape of the result: the array flags
	// reject a scalar input or wrap the result, so false is not "valid false".
	filterRequireArray  = 16777216
	filterForceArray    = 67108864
	filterNullOnFailure = 134217728
	// The boolean filter strips these ASCII bytes only; any other leading or
	// trailing whitespace (form feed, NBSP, ...) makes the input invalid.
	filterTrimSet = " \t\n\r\v"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "ValidatedBooleanFalseRejectedAsInvalid" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KBinary} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.File.Recovered() || !semanticquery.NativeCallbackReachable(ctx, n) {
		return
	}
	b := n.(*syntax.Binary)
	if b.Op.Kind != syntax.TIsIdentical {
		return
	}
	var c *syntax.FuncCall
	if _, _, ok := astquery.Operands(b, func(call, constant syntax.Expr) bool {
		sentinel, k := syntax.UnwrapParens(constant).(*syntax.ConstFetch)
		if !k || semanticquery.GlobalConstName(ctx, sentinel) != "false" {
			return false
		}
		var ok bool
		c, ok = syntax.UnwrapParens(call).(*syntax.FuncCall)
		return ok && semanticquery.NativeBuiltin(ctx, c, "filter_var")
	}); !ok {
		return
	}
	filter, known := semanticquery.NativeContractInt(ctx, semanticquery.CallArgument(c.Args, 1, "filter"))
	if !known || filter != filterValidateBool {
		return
	}
	flags := semanticquery.CallArgument(c.Args, 2, "options")
	if flags != nil {
		bits, fk := semanticquery.NativeContractInt(ctx, flags)
		if !fk || bits&(filterNullOnFailure|filterRequireArray|filterForceArray) != 0 {
			return
		}
	}
	value, vk := semanticquery.NativeString(ctx, semanticquery.CallArgument(c.Args, 0, "value"))
	if !vk {
		return
	}
	switch strings.ToLower(strings.Trim(value, filterTrimSet)) {
	case "", "0", "false", "off", "no":
	default:
		return
	}
	branch, ok := b.Parent().(*syntax.If)
	if ok && semanticquery.TerminalOutcome(ctx, branch.Body, false) {
		ctx.ReportNode(b, message)
	}
}
