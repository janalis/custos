package semanticquery

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// NameRead tells how a node may read locals of its scope without naming
// them as variables.
type NameRead int

const (
	// ReadsNoName: the node itself reads no local by name.
	ReadsNoName NameRead = iota
	// ReadsNames: compact() with known names.
	ReadsNames
	// ReadsAnyName: compact() with computed names, get_defined_vars(),
	// eval or a variable variable.
	ReadsAnyName
	// ReadsInFile: an included file, which shares the scope.
	ReadsInFile
	// ReadsArguments: func_get_args() or func_get_arg(), which return the
	// current values of the parameters from PHP 7.0 on.
	ReadsArguments
)

// LocalsReadByName reports how n alone (not the nodes below it) reads
// locals by name, with the names of ReadsNames. Which nodes share the scope
// is the caller's to decide: a closure and a named function have their own.
func LocalsReadByName(ctx *analysis.Context, n syntax.Node) (NameRead, []string) {
	switch x := n.(type) {
	case *syntax.Eval:
		return ReadsAnyName, nil
	case *syntax.Include:
		return ReadsInFile, nil
	case *syntax.Variable:
		if namesLocalAtRuntime(x) {
			return ReadsAnyName, nil
		}
	case *syntax.FuncCall:
		switch ctx.GlobalFunctionName(x) {
		case "get_defined_vars":
			return ReadsAnyName, nil
		case "compact":
			args, ok := astquery.CallArgValues(x)
			if !ok {
				return ReadsAnyName, nil
			}
			var names []string
			for _, a := range args {
				if names, ok = compactNames(a, names); !ok {
					return ReadsAnyName, nil
				}
			}
			return ReadsNames, names
		case "func_get_args", "func_get_arg":
			if ctx.PHP.AtLeast(phpversion.PHP70) {
				return ReadsArguments, nil
			}
		}
	}
	return ReadsNoName, nil
}

// compactNames adds to names those an argument of compact() gives: a
// string, or an array of arguments; ok is false when one is computed.
func compactNames(e syntax.Expr, names []string) (_ []string, ok bool) {
	if name, _, ok := astquery.QuotedStringRaw(e); ok {
		return append(names, name), true
	}
	arr, ok := syntax.UnwrapParens(e).(*syntax.Array)
	if !ok {
		return names, false
	}
	for _, it := range arr.Items {
		if it != nil && it.Value != nil {
			if names, ok = compactNames(it.Value, names); !ok {
				return names, false
			}
		}
	}
	return names, true
}

// namesLocalAtRuntime reports a variable variable (`$$n`, `${expr}`);
// `Foo::$$n` names a static property instead.
func namesLocalAtRuntime(v *syntax.Variable) bool {
	if v.NameExpr == nil {
		return false
	}
	fetch, ok := v.Parent().(*syntax.StaticPropertyFetch)
	return !ok || fetch.Name != syntax.Expr(v)
}
