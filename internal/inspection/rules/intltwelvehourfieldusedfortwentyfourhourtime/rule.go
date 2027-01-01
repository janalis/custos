// Package intltwelvehourfieldusedfortwentyfourhourtime implements the native IntlTwelveHourFieldUsedForTwentyFourHourTime inspection.
package intltwelvehourfieldusedfortwentyfourhourtime

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Use the 24-hour calendar field."

type rule struct{}

// New returns the IntlTwelveHourFieldUsedForTwentyFourHourTime inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "IntlTwelveHourFieldUsedForTwentyFourHourTime" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KMethodCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	c := n.(*syntax.MethodCall)
	if !semanticquery.NativeMethod(ctx, c, "IntlCalendar", "set") {
		return
	}
	field := semanticquery.CallArgument(c.Args, 0, "field")
	hour := semanticquery.CallArgument(c.Args, 1, "value")
	value, ok := semanticquery.NativeInt(ctx, hour)
	if !ok || value < 12 || value > 23 || !semanticquery.BuiltinClassConstant(ctx, field, "IntlCalendar", "FIELD_HOUR") {
		return
	}
	constant := syntax.UnwrapParens(field).(*syntax.ClassConstFetch)
	ctx.ReportNode(c, message, astquery.ReplaceFix(constant.Name.Span(), "FIELD_HOUR_OF_DAY"))
}
