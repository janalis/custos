// Package gmpdivisionpairusedasnumber implements the native GmpDivisionPairUsedAsNumber inspection.
package gmpdivisionpairusedasnumber

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Select a quotient or remainder before using the GMP result."

type rule struct{}

// New returns the GmpDivisionPairUsedAsNumber inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "GmpDivisionPairUsedAsNumber" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	c := n.(*syntax.FuncCall)
	name := semanticquery.NativeBuiltinName(ctx, c)
	var positions []string
	switch name {
	case "gmp_strval", "gmp_intval", "gmp_abs", "gmp_neg", "gmp_sqrt", "gmp_pow":
		// gmp_pow: only the base is a GMP operand; the exponent is a plain int.
		positions = []string{"num"}
	case "gmp_add", "gmp_sub", "gmp_mul", "gmp_cmp", "gmp_div_q", "gmp_div_r", "gmp_div_qr", "gmp_mod":
		positions = []string{"num1", "num2"}
	default:
		return
	}
	for i, argName := range positions {
		v := semanticquery.NativeValue(ctx, semanticquery.CallArgument(c.Args, i, argName))
		producer, ok := v.(*syntax.FuncCall)
		if ok && semanticquery.NativeBuiltin(ctx, producer, "gmp_div_qr") {
			ctx.ReportNode(c, message)
			return
		}
	}
}
