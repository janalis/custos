package opassignshortsyntax

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// opAssignShortSyntax suggests compound assignments for `$v = $v op x`.
type opAssignShortSyntax struct{}

func (opAssignShortSyntax) ID() string               { return "OpAssignShortSyntax" }
func (opAssignShortSyntax) Semantic()                {}
func (opAssignShortSyntax) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KAssign} }

// opAssignEligible lists the binary operators with a compound form.
var opAssignEligible = map[syntax.TokenKind]string{
	syntax.TPlus: "+", syntax.TMinus: "-", syntax.TMul: "*", syntax.TDiv: "/", syntax.TMod: "%",
	syntax.TDot: ".", syntax.TAmpersand: "&", syntax.TBar: "|", syntax.TCaret: "^",
	syntax.TSl: "<<", syntax.TSr: ">>",
}

func (opAssignShortSyntax) Check(ctx *analysis.Context, n syntax.Node) {
	a := n.(*syntax.Assign)
	if a.Op.Kind != syntax.TEqual || a.ByRef || a.Var == nil || a.Value == nil || a.Span().Len() == 0 {
		return
	}
	switch a.Var.(type) {
	case *syntax.Array, *syntax.List:
		return
	}
	bin, ok := syntax.UnwrapParens(a.Value).(*syntax.Binary)
	if !ok {
		return
	}
	op, ok := opAssignEligible[bin.Op.Kind]
	if !ok {
		return
	}
	// D2: walk the left spine.
	var frags []syntax.Expr
	var base syntax.Expr = bin
	for {
		b, ok := base.(*syntax.Binary)
		if !ok || b.Op.Kind != bin.Op.Kind {
			break
		}
		frags = append(frags, b.Right)
		base = b.Left
	}
	if _, ok := base.(*syntax.Binary); ok { // D3: stopped on another operator
		return
	}
	if !astquery.EquivalentFoldNames(ctx.File, base, a.Var) {
		return
	}
	if opAssignTargetWrites(a.Var) {
		// `$m[$i++] = $m[$i++] + 1` evaluates the target twice; the
		// compound form once.
		return
	}
	if len(frags) > 1 && op != "+" && op != "." && op != "*" { // D4
		return
	}
	for _, f := range frags { // D5
		if _, ok := f.(*syntax.Binary); ok || f == nil {
			return
		}
	}
	if dim, ok := a.Var.(*syntax.ArrayDimFetch); ok { // E1
		if t := ctx.TypeOf(dim.Var); !t.IsUnknown() && t.Has("string") {
			return
		}
	}
	var sb strings.Builder
	sb.WriteString(ctx.Text(base))
	sb.WriteString(" " + op + "= ")
	for i := len(frags) - 1; i >= 0; i-- {
		sb.WriteString(ctx.Text(frags[i]))
		if i > 0 {
			sb.WriteString(" " + op + " ")
		}
	}
	repl := sb.String()
	span := a.Span()
	msg := "Use the compound form '" + repl + "'."
	if !opAssignFixable(a.Var, op, frags) || astquery.DropsComment(ctx.File, span, repl) { // custos: keep comments
		ctx.Report(span, msg)
		return
	}
	fix := astquery.EditFix("Use the compound assignment", span, repl)
	// The long form evaluates the target twice, the compound form once.
	fix.Risky = flowquery.MayHaveSideEffects(a.Var)
	ctx.Report(span, msg, fix)
}

// opAssignFixable reports whether the compound form provably computes the
// same value. frags holds the fragments right to left.
func opAssignFixable(target syntax.Expr, op string, frags []syntax.Expr) bool {
	// `($v + a) + b` is not `$v + (a + b)` for floats or when an integer
	// intermediate overflows; only concatenation regroups freely.
	if len(frags) > 1 && op != "." {
		return false
	}
	// The long form reads a property, element or variable-variable target
	// before evaluating the fragment, the compound form after: a fragment
	// that may write the target changes the result. A plain variable is
	// read late in both forms, so only the fragments after the first matter:
	// the long form has already combined the target with the first one when
	// they run.
	checked := frags
	if _, plain := astquery.PlainVariableName(target); plain {
		checked = frags[:len(frags)-1]
	}
	for _, f := range checked {
		if flowquery.MayHaveSideEffects(f) {
			return false
		}
	}
	return true
}

// opAssignTargetWrites reports whether evaluating the target writes
// something (an assignment or ++/--; closures excluded). Calls are left
// alone: in a target they are almost always getters, and the fix is risky.
func opAssignTargetWrites(e syntax.Expr) bool {
	found := false
	syntax.Inspect(e, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.Closure, *syntax.ArrowFunction:
			return false
		case *syntax.Assign, *syntax.IncDec:
			found = true
		}
		return !found
	})
	return found
}
