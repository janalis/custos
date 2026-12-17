package semanticquery

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// NativeArrayEntries evaluates literal array keys with PHP's overwrite and
// next-index behavior. Unknown keys do not yield a fabricated element count.
func NativeArrayEntries(ctx *analysis.Context, e syntax.Expr) (map[string]syntax.Expr, bool) {
	a := NativeArray(ctx, e)
	if a == nil {
		return nil, false
	}
	entries := make(map[string]syntax.Expr, len(a.Items))
	next := int64(0)
	for _, item := range a.Items {
		key := "i:" + strconv.FormatInt(next, 10)
		if item.Key != nil {
			var ok bool
			key, ok = NativeArrayKey(ctx, item.Key)
			if !ok {
				return nil, false
			}
		}
		if key[:2] == "i:" {
			n, _ := strconv.ParseInt(key[2:], 10, 64)
			if n >= next || (len(entries) == 0 && ctx.PHP.AtLeast(phpversion.PHP83)) {
				if n == 1<<63-1 {
					return nil, false
				}
				next = n + 1
			}
		}
		entries[key] = item.Value
	}
	return entries, true
}

// NativeArrayKey canonicalizes known integer/string keys using PHP's decimal
// string conversion. Other key types remain unknown to avoid coercion guesses.
func NativeArrayKey(ctx *analysis.Context, e syntax.Expr) (string, bool) {
	if n, ok := NativeInt(ctx, e); ok {
		return "i:" + strconv.FormatInt(n, 10), true
	}
	if s, ok := NativeString(ctx, e); ok {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil && strconv.FormatInt(n, 10) == s {
			return "i:" + s, true
		}
		return "s:" + s, true
	}
	return "", false
}

// ArgumentState distinguishes an omitted parameter from an uncertain binding.
type ArgumentState uint8

const (
	ArgumentMissing ArgumentState = iota
	ArgumentBound
	ArgumentUnknown
)

// CallArgumentBinding finds a positional or named argument. Unpacking and
// duplicate bindings cannot establish absence or a value. In a partial
// application (`f(?, $x)`, PHP 8.6) a `?` takes its position or name with
// no value, and a trailing `...` leaves every argument not written before
// it to the closure's call: such arguments are unknown, the written ones
// bound. Names from the index may include the parameter's leading dollar
// sign.
func CallArgumentBinding(list *syntax.ArgList, position int, name string) (syntax.Expr, ArgumentState) {
	if list == nil {
		return nil, ArgumentMissing
	}
	name = strings.TrimPrefix(name, "$")
	var result syntax.Expr
	pos := 0
	for _, node := range list.Args {
		switch hole := node.(type) {
		case *syntax.VariadicPlaceholder:
			if result == nil {
				return nil, ArgumentUnknown
			}
			return result, ArgumentBound
		case *syntax.ArgPlaceholder:
			matches := hole.Name != nil && hole.Name.Value == name
			if hole.Name == nil {
				matches = pos == position
				pos++
			}
			if matches {
				return nil, ArgumentUnknown
			}
			continue
		}
		arg := node.(*syntax.Arg)
		if arg.Unpack {
			return nil, ArgumentUnknown
		}
		matches := arg.Name != nil && arg.Name.Value == name
		if arg.Name == nil {
			matches = pos == position
			pos++
		}
		if matches {
			if result != nil {
				return nil, ArgumentUnknown
			}
			result = arg.Value
		}
	}
	if result == nil {
		return nil, ArgumentMissing
	}
	return result, ArgumentBound
}

// CallArgumentOmitted reports whether the parameter is provably not passed,
// so that PHP uses its default value.
func CallArgumentOmitted(list *syntax.ArgList, position int, name string) bool {
	_, state := CallArgumentBinding(list, position, name)
	return state == ArgumentMissing
}

// CallArgument returns a proven argument value. Callers requiring proof of
// omission must use CallArgumentBinding instead of comparing this with nil.
func CallArgument(list *syntax.ArgList, position int, name string) syntax.Expr {
	value, _ := CallArgumentBinding(list, position, name)
	return value
}

// NativeValue returns a single discovered expression, retaining the distinction
// between unknown values and literals. The discovery procedure is bounded.
func NativeValue(ctx *analysis.Context, e syntax.Expr) syntax.Expr {
	if e == nil {
		return nil
	}
	if _, ok := syntax.UnwrapParens(e).(*syntax.Variable); ok {
		v, known := ctx.Flow().Resolve(e)
		if !known || nativePartial(NativeUnsilenced(v)) {
			return nil
		}
		return NativeUnsilenced(v)
	}
	e = syntax.UnwrapParens(e)
	if e == nil || e.Span().Len() == 0 {
		return nil
	}
	// Candidate discovery expands only these non-variable forms. Everything
	// else already is its single candidate, so it needs neither a walk nor
	// a semantic environment. Keep this dispatch aligned with discoverer.
	switch n := e.(type) {
	case *syntax.PropertyFetch, *syntax.StaticPropertyFetch, *syntax.ClassConstFetch, *syntax.ConstFetch, *syntax.Ternary:
	case *syntax.Binary:
		if n.Op.Kind != syntax.TCoalesce {
			return NativeUnsilenced(e)
		}
	default:
		return NativeUnsilenced(e)
	}
	values, known := DiscoverValuesKnown(ctx.Types(), e)
	if !known || len(values) != 1 {
		return nil
	}
	return NativeUnsilenced(values[0])
}

// HoldsPartialClosure reports a variable whose one known value is a partial
// application (`$h = hash_init('md5', ...)`): it holds a closure, so a rule
// about what the call returns does not apply to it.
func HoldsPartialClosure(ctx *analysis.Context, e syntax.Expr) bool {
	if _, ok := syntax.UnwrapParens(e).(*syntax.Variable); !ok {
		return false
	}
	v, known := ctx.Flow().Resolve(e)
	return known && nativePartial(NativeUnsilenced(v))
}

// nativePartial reports a partial application (`f(...)`, `f(?, 1)`,
// `$o->m(?)`): a variable assigned one holds a closure, not the call's
// result, so a rule tracing the variable's value must not read the call.
func nativePartial(e syntax.Expr) bool {
	switch c := e.(type) {
	case *syntax.FuncCall:
		return c.Args.Partial()
	case *syntax.MethodCall:
		return c.Args.Partial()
	case *syntax.StaticCall:
		return c.Args.Partial()
	}
	return false
}

// NativeUnsilenced looks through parentheses and the `@` operator: silencing
// a call hides its diagnostics, its result is the result of the call.
func NativeUnsilenced(e syntax.Expr) syntax.Expr {
	for {
		e = syntax.UnwrapParens(e)
		silenced, ok := e.(*syntax.Unary)
		if !ok || silenced.Op.Kind != syntax.TAt {
			return e
		}
		e = silenced.Expr
	}
}

// NativeArray resolves a literal array with no spread or referenced items.
// Such arrays have a statically known number of entries and stable values.
func NativeArray(ctx *analysis.Context, e syntax.Expr) *syntax.Array {
	a, ok := NativeValue(ctx, e).(*syntax.Array)
	if !ok {
		return nil
	}
	for _, item := range a.Items {
		if item == nil || item.Unpack || item.ByRef {
			return nil
		}
	}
	return a
}

// NativeString returns a decoded single string literal, not interpolated text.
func NativeString(ctx *analysis.Context, e syntax.Expr) (string, bool) {
	return astquery.QuotedStringValue(NativeValue(ctx, e))
}

// nativeStepBudget bounds the chain of steps followed back to a literal.
const nativeStepBudget = 16

// NativeInt returns a known integer literal, including its unary sign. A
// variable that held a known integer and was then stepped with `++`/`--` or
// `+=`/`-=` a known integer, on the only path to the read, has the stepped
// value.
func NativeInt(ctx *analysis.Context, e syntax.Expr) (int64, bool) {
	return nativeInt(ctx, e, nativeStepBudget)
}

func nativeInt(ctx *analysis.Context, e syntax.Expr, budget int) (int64, bool) {
	_, variable := syntax.UnwrapParens(e).(*syntax.Variable)
	e = NativeValue(ctx, e)
	if variable && budget > 0 {
		// The flow value of a stepped variable is the step itself; the
		// operand it reads still holds the value before the step.
		var before syntax.Expr
		delta, stepped := int64(0), false
		switch step := e.(type) {
		case *syntax.IncDec:
			before, delta, stepped = step.Var, 1, true
			if step.Op.Kind == syntax.TDec {
				delta = -1
			}
		case *syntax.Assign:
			if step.Op.Kind == syntax.TPlusEqual || step.Op.Kind == syntax.TMinusEqual {
				before = step.Var
				// A known operand is never the minimum integer, which PHP
				// reads as a float, so its negation cannot overflow.
				delta, stepped = nativeInt(ctx, step.Value, budget-1)
				if step.Op.Kind == syntax.TMinusEqual {
					delta = -delta
				}
			}
		}
		if stepped {
			base, known := nativeInt(ctx, before, budget-1)
			sum := base + delta
			// An overflowing sum is a float in PHP.
			if !known || (delta > 0) != (sum > base) && delta != 0 {
				return 0, false
			}
			return sum, true
		}
	}
	if constant, ok := e.(*syntax.ConstFetch); ok {
		if resolved := ResolveConstant(ctx.Types(), constant); resolved != nil {
			// A declared value carries its sign, which the literal parser rejects.
			n, ok := astquery.ParseIntLiteral(strings.TrimPrefix(resolved.Value, "-"))
			if strings.HasPrefix(resolved.Value, "-") {
				n = -n
			}
			return n, ok
		}
	}
	negative := false
	if unary, ok := e.(*syntax.Unary); ok {
		if unary.Op.Kind != syntax.TMinus && unary.Op.Kind != syntax.TPlus {
			return 0, false
		}
		negative = unary.Op.Kind == syntax.TMinus
		e = syntax.UnwrapParens(unary.Expr)
	}
	lit, ok := e.(*syntax.Literal)
	if !ok || lit.LitKind != syntax.LitInt {
		return 0, false
	}
	n, ok := astquery.ParseIntLiteral(lit.Raw)
	if negative {
		n = -n
	}
	return n, ok
}

// NativeFlag proves the presence or absence of a bit in a known flag value.
// Dynamic values remain unknown even when a nearby literal looks reassuring.
func NativeFlag(ctx *analysis.Context, e syntax.Expr, mask int64) (bool, bool) {
	if e == nil {
		return false, true
	}
	if n, ok := NativeInt(ctx, e); ok {
		return n&mask != 0, true
	}
	if binary, ok := NativeValue(ctx, e).(*syntax.Binary); ok && binary.Op.Kind == syntax.TBar {
		a, ak := NativeFlag(ctx, binary.Left, mask)
		b, bk := NativeFlag(ctx, binary.Right, mask)
		return a || b, ak && bk
	}
	return false, false
}

// NativeTruth returns PHP truthiness only for known scalar literals.
func NativeTruth(ctx *analysis.Context, e syntax.Expr) (bool, bool) {
	e = NativeValue(ctx, e)
	if b, ok := astquery.BoolConst(e); ok {
		return b, true
	}
	if n, ok := NativeInt(ctx, e); ok {
		return n != 0, true
	}
	if s, ok := NativeString(ctx, e); ok {
		return s != "" && s != "0", true
	}
	if c, ok := e.(*syntax.ConstFetch); ok && c.Name != nil && c.Name.Value == "null" {
		return false, true
	}
	if lit, ok := e.(*syntax.Literal); ok && lit.LitKind == syntax.LitFloat {
		v, err := strconv.ParseFloat(lit.Raw, 64)
		return v != 0, err == nil
	}
	return false, false
}

// KnownByteLength returns the length in bytes of e when it is known: a
// string, or a local holding random_bytes() or str_repeat() of known size.
func KnownByteLength(ctx *analysis.Context, e syntax.Expr) (int64, bool) {
	if text, ok := NativeString(ctx, e); ok {
		return int64(len(text)), true
	}
	c, ok := NativeLocalValue(ctx, e).(*syntax.FuncCall)
	if !ok {
		return 0, false
	}
	switch NativeBuiltinName(ctx, c) {
	case "random_bytes":
		size, known := NativeContractInt(ctx, CallArgument(c.Args, 0, "length"))
		return size, known && size > 0
	case "str_repeat":
		text, known := NativeString(ctx, CallArgument(c.Args, 0, "string"))
		count, ok := NativeContractInt(ctx, CallArgument(c.Args, 1, "times"))
		if known && ok && count >= 0 && count <= 1<<30 {
			return int64(len(text)) * count, true
		}
	}
	return 0, false
}

// NativeByteLength returns the byte length of the string e holds: a known
// string, `random_bytes(n)` with n > 0, or `str_repeat` of a known string a
// known number of times (at most 1048576).
func NativeByteLength(ctx *analysis.Context, e syntax.Expr) (int64, bool) {
	if s, ok := NativeString(ctx, e); ok {
		return int64(len(s)), true
	}
	call, ok := NativeValue(ctx, e).(*syntax.FuncCall)
	if !ok {
		return 0, false
	}
	switch NativeBuiltinName(ctx, call) {
	case "random_bytes":
		n, ok := NativeInt(ctx, CallArgument(call.Args, 0, "length"))
		return n, ok && n > 0
	case "str_repeat":
		s, ok := NativeString(ctx, CallArgument(call.Args, 0, "string"))
		n, known := NativeInt(ctx, CallArgument(call.Args, 1, "times"))
		if ok && known && n >= 0 && n <= 1048576 {
			return int64(len(s)) * n, true
		}
	}
	return 0, false
}

// NativeNumber returns the number e holds: a known integer, or a float
// literal, optionally signed by a unary `-` or `+`.
func NativeNumber(ctx *analysis.Context, e syntax.Expr) (float64, bool) {
	if n, ok := NativeInt(ctx, e); ok {
		return float64(n), true
	}
	value := NativeValue(ctx, e)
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
