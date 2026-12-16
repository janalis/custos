package flowquery

import "github.com/janalis/custos/internal/php/syntax"

// Shorthands the tests read: production code passes argument effects.

func PossibleValuesKnown(f *syntax.File, e syntax.Expr) ([]syntax.Expr, bool) {
	return PossibleValuesWithReferences(f, e, nil)
}

func PossibleValues(f *syntax.File, e syntax.Expr) []syntax.Expr {
	vals, _ := PossibleValuesKnown(f, e)
	return vals
}

func PossibleValuesComplete(f *syntax.File, e syntax.Expr) ([]syntax.Expr, bool) {
	return CompleteValuesWithReferences(f, e, nil)
}

func SingleStringLiteral(f *syntax.File, e syntax.Expr) syntax.Expr {
	return StringLiteralWithReferences(f, e, nil)
}
