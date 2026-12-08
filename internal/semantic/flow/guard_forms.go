package flow

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

// refineVariable refines a variable tested for truth, or an assignment
// tested by the value it stores.
func (e *Env) refineVariable(n syntax.Expr, f *frame, truth bool) {
	if truth {
		if assignment, ok := n.(*syntax.Assign); ok && assignment.Op.Kind == syntax.TEqual && !assignment.ByRef {
			refineIndirectClose(syntax.UnwrapParens(assignment.Value), f)
		}
		if variable, ok := n.(*syntax.Variable); ok {
			value := f.vars.value(variable.Name)
			if value.Complete && !value.replaced() && value.Invalidated == 0 {
				refineIndirectClose(value.Expr, f)
			}
		}
		exclude(n, f, true, true)
	}
	if flag, ok := n.(*syntax.Variable); ok && flag.NameExpr == nil {
		// A boolean that stores a test stands for it while the values
		// the test read are still the ones in place.
		if test := e.stored(flag, f); test != nil {
			e.refine(test, f, truth)
		}
	}
}

// refineBinary refines the operands of a comparison, a coalescing default,
// or a logical or bitwise combination of tests.
func (e *Env) refineBinary(n *syntax.Binary, f *frame, truth bool) {
	if truth && n.Op.Kind == syntax.TCoalesce && falsyConstant(n.Right) {
		// `$v['k'] ?? null` holds only where $v['k'] is set and holds,
		// as isset() and a truth test of it would.
		exclude(n.Left, f, true, true)
		exclude(indexed(n.Left), f, true, true)
	}
	// A constant-first comparison states the same fact.
	e.refineInts(n, f, truth)
	if text := e.nonEmptyText(n, truth); text != nil {
		// null, whose strlen() PHP deprecates, stays a possible value.
		exclude(text, f, true, false)
	}
	written := n
	mirrored := constantOperand(n.Left) && !constantOperand(n.Right)
	if mirrored {
		copy := *n
		copy.Left, copy.Right = n.Right, n.Left
		n = &copy
	}
	if (truth && (n.Op.Kind == syntax.TBooleanAnd || n.Op.Kind == syntax.TAnd)) || (!truth && (n.Op.Kind == syntax.TBooleanOr || n.Op.Kind == syntax.TOr)) {
		// The frame already holds what the right operand wrote: a fact
		// about the left operand describes a value that may be gone.
		if !e.rebinds(n.Right, n.Left, f) {
			e.refine(n.Left, f, truth)
		}
		e.refine(n.Right, f, truth)
	}
	if (!truth && (n.Op.Kind == syntax.TBooleanAnd || n.Op.Kind == syntax.TAnd)) || (truth && (n.Op.Kind == syntax.TBooleanOr || n.Op.Kind == syntax.TOr)) {
		if !chainPrefix(written) {
			refineAllowList(n, f, truth)
		}
		// Either operand decided. The right one ran only once the left
		// one had not: what it tests of a value it assigns in place is
		// settled for that value, whichever operand decided.
		e.refineAssigned(written, f, truth)
	}
	if (!truth && n.Op.Kind == syntax.TBar) || (truth && n.Op.Kind == syntax.TAmpersand) {
		// A bitwise operation evaluates both operands and combines them
		// as numbers: `|` is zero only when each is, `&` is not zero
		// only when neither is. That settles an operand that is a test.
		if e.boolean(n.Left) && !e.rebinds(n.Right, n.Left, f) {
			e.refine(n.Left, f, truth)
		}
		if e.boolean(n.Right) {
			e.refine(n.Right, f, truth)
		}
	}
	flag := constantName(n.Right)
	if flag == "true" || flag == "false" {
		equal := n.Op.Kind == syntax.TIsEqual || n.Op.Kind == syntax.TIsIdentical
		unequal := n.Op.Kind == syntax.TIsNotEqual || n.Op.Kind == syntax.TIsNotIdentical
		if (equal || unequal) && (truth == equal) == (flag == "true") {
			refineIndirectClose(n.Left, f)
		}
	}
	if (truth && n.Op.Kind == syntax.TIsIdentical) || (!truth && n.Op.Kind == syntax.TIsNotIdentical) {
		if variable, ok := syntax.UnwrapParens(n.Left).(*syntax.Variable); ok && variable.NameExpr == nil {
			if _, literal := literalText(n.Right); literal {
				f.setVar(variable.Name, pinTo(n.Right, narrowed(f, variable.Name)))
			}
		}
	}
	if (!truth && n.Op.Kind == syntax.TIsIdentical) || (truth && n.Op.Kind == syntax.TIsNotIdentical) {
		exclude(n.Left, f, flag == "false", flag == "null")
	}
	// A value loosely different from false or null is neither of them;
	// so is one loosely different from '', 0 or 0.0, which both equal,
	// and one loosely equal to true. Loosely different from '0', it is
	// not false (`null == '0'` does not hold).
	if (!truth && n.Op.Kind == syntax.TIsEqual) || (truth && n.Op.Kind == syntax.TIsNotEqual) {
		if flag == "false" || flag == "null" {
			exclude(n.Left, f, true, true)
		} else if nonFalse, nonNull := looseFalsy(n.Right); nonFalse {
			exclude(n.Left, f, true, nonNull)
		}
	}
	if ((truth && n.Op.Kind == syntax.TIsEqual) || (!truth && n.Op.Kind == syntax.TIsNotEqual)) && flag == "true" {
		exclude(n.Left, f, true, true)
	}
	if (truth && n.Op.Kind == syntax.TIsIdentical) || (!truth && n.Op.Kind == syntax.TIsNotIdentical) {
		if call, ok := n.Left.(*syntax.FuncCall); ok {
			name, builtin := e.callName(call)
			zero, known := literalText(n.Right)
			if args, valid := e.guardArguments(call); valid && builtin && name == "preg_match" && known && zero == "0" && len(args) >= 2 {
				pattern, subject := args[0], args[1]
				text, known := literalText(pattern.Value)
				variable, vok := subject.Value.(*syntax.Variable)
				if known && vok && (text == `/[\r\n]/` || text == `/[\n\r]/`) {
					v := f.vars.value(variable.Name)
					v.Safe |= Header
					v.setHeaderMask(3)
					f.setVar(variable.Name, v)
				}

			}
		}
		if call, ok := n.Left.(*syntax.FuncCall); ok && e.types.ResolveFunction(call) != nil {
			name, builtin := e.callName(call)
			if args, valid := e.guardArguments(call); valid && builtin && name == "strlen" && len(args) == 1 {
				arg := args[0]
				variable, ok := arg.Value.(*syntax.Variable)
				length, known := literalText(n.Right)
				if ok && known {
					if number, err := strconv.ParseInt(length, 10, 64); err == nil {
						v := f.vars.value(variable.Name)
						v.edit(func(x valueExt) valueExt { x.length, x.lengthKnown = number, true; return x })
						f.setVar(variable.Name, v)
					}
				}

			}
		}
	}
}

// refineMethodCall refines what a method call that held settles about its
// receiver.
func (e *Env) refineMethodCall(n *syntax.MethodCall, f *frame, truth bool) {
	if truth {
		refineIndirectClose(n, f)
	}
	name, builtin := e.callName(n)
	if truth && builtin && name == "begintransaction" {
		if variable, ok := n.Var.(*syntax.Variable); ok {
			value := f.vars.value(variable.Name)
			if state, ok := f.states[value.Identity]; ok {
				state.Successful = true
				f.states[value.Identity] = state
			}
		}
	}
}

// stored returns the test a flag variable holds (`$ok = $u !== false`) when
// its outcome still describes the frame: every variable the test read has the
// producer it had then. A test that assigns, or reads a value of unknown
// origin, is not followed, nor is a flag that merely copies another one.
func (e *Env) stored(flag *syntax.Variable, f *frame) syntax.Expr {
	test := syntax.UnwrapParens(f.vars.value(flag.Name).Expr)
	switch test.(type) {
	case *syntax.Binary, *syntax.Unary, *syntax.FuncCall, *syntax.Isset, *syntax.Empty, *syntax.Instanceof:
	default:
		return nil
	}
	r := e.scopes[syntax.EnclosingVariableScope(flag)]
	current := true
	syntax.Inspect(test, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Assign, *syntax.IncDec, *syntax.Closure, *syntax.ArrowFunction:
			current = false
		case *syntax.Variable:
			then, now := r.values.at(x), f.vars.value(x.Name)
			current = current && x.NameExpr == nil && now.Expr != nil && then.Expr == now.Expr && then.Invalidated == now.Invalidated
		}
		return current
	})
	if !current {
		return nil
	}
	return test
}

// falsyConstant reports a constant PHP reads as false: null, false, 0,
// 0.0, ” or '0' written as such.
func falsyConstant(x syntax.Expr) bool {
	switch c := syntax.UnwrapParens(x).(type) {
	case *syntax.ConstFetch:
		name := strings.ToLower(strings.TrimPrefix(c.Name.Value, `\`))
		return name == "null" || name == "false"
	case *syntax.Literal:
		switch c.Raw {
		case "0", "0.0", "''", `""`, "'0'", `"0"`:
			return true
		}
	}
	return false
}

// nonEmptyText returns the argument of strlen() or mb_strlen() when
// comparison n, holding as truth says, bounds its length to at least one
// (`strlen($s) > 0`, `48 > strlen($s)` that does not hold): false reads as
// the empty text there, of length zero.
func (e *Env) nonEmptyText(n *syntax.Binary, truth bool) syntax.Expr {
	call, ok := syntax.UnwrapParens(n.Left).(*syntax.FuncCall)
	bound := n.Right
	op := n.Op.Kind
	if !ok {
		call, ok = syntax.UnwrapParens(n.Right).(*syntax.FuncCall)
		bound, op = n.Left, syntax.MirroredComparison[op]
	}
	if !truth {
		op = map[syntax.TokenKind]syntax.TokenKind{
			syntax.TGreater: syntax.TIsSmallerOrEqual, syntax.TIsSmallerOrEqual: syntax.TGreater,
			syntax.TLess: syntax.TIsGreaterOrEqual, syntax.TIsGreaterOrEqual: syntax.TLess,
		}[op]
	}
	text, known := literalText(bound)
	if !ok || !known {
		return nil
	}
	least, err := strconv.ParseInt(text, 10, 64)
	if err != nil || !(op == syntax.TGreater && least >= 0 || op == syntax.TIsGreaterOrEqual && least >= 1) {
		return nil
	}
	name, builtin := e.callName(call)
	args, valid := e.guardArguments(call)
	if !builtin || !valid || len(args) == 0 || name != "strlen" && name != "mb_strlen" {
		return nil
	}
	return args[0].Value
}

// pinTo is a binding pinned to literal by an identity test. It remembers
// held, the binding the test narrowed (see valueExt.pinned).
func pinTo(literal syntax.Expr, held *Value) Value {
	// A literal is a string or a number: never false or null.
	pin := Value{Complete: true, Expr: literal, Safe: allContexts, NonFalse: true, NonNull: true, plain: true, deep: true}
	pin.setPinned(held)
	return pin
}

// narrowed is the binding a test of the variable narrows: what the frame
// holds, or, when a test already pinned it, what that test narrowed. It is
// nil for a variable the frame does not track.
func narrowed(f *frame, name string) *Value {
	before, tracked := f.vars.lookup(name)
	switch {
	case !tracked:
		return nil
	case before.pinned() != nil:
		return before.pinned()
	}
	return &before
}

// chainPrefix reports a left operand of the same short-circuit operation:
// the operation it begins is refined whole. Refined on its own, as the
// path that skips the rest of a chain refines it, it would make every
// chain walk each of its prefixes.
func chainPrefix(n *syntax.Binary) bool {
	var child syntax.Node = n
	parent := n.Parent()
	for {
		paren, ok := parent.(*syntax.Paren)
		if !ok {
			break
		}
		child, parent = paren, paren.Parent()
	}
	outer, ok := parent.(*syntax.Binary)
	return ok && syntax.Node(outer.Left) == child && orOperator(outer.Op.Kind) == orOperator(n.Op.Kind) && andOperator(outer.Op.Kind) == andOperator(n.Op.Kind)
}

func orOperator(k syntax.TokenKind) bool  { return k == syntax.TBooleanOr || k == syntax.TOr }
func andOperator(k syntax.TokenKind) bool { return k == syntax.TBooleanAnd || k == syntax.TAnd }

// refineAllowList refines an allow-list that held: identity tests of one
// variable against literals, joined by `||` (`$f === 'a' || $f === 'b'`) or
// negated and joined by `&&` that failed. The variable holds one of the
// literals: the join of a pin to each, which all narrowed one binding.
func refineAllowList(n *syntax.Binary, f *frame, truth bool) {
	var name string
	var literals []syntax.Expr
	var collect func(x syntax.Expr) bool
	collect = func(x syntax.Expr) bool {
		b, ok := syntax.UnwrapParens(x).(*syntax.Binary)
		if !ok {
			return false
		}
		switch b.Op.Kind {
		case syntax.TBooleanOr, syntax.TOr:
			return truth && collect(b.Left) && collect(b.Right)
		case syntax.TBooleanAnd, syntax.TAnd:
			return !truth && collect(b.Left) && collect(b.Right)
		case syntax.TIsIdentical, syntax.TIsNotIdentical:
			if (b.Op.Kind == syntax.TIsIdentical) != truth {
				return false
			}
		default:
			return false
		}
		variable, literal := b.Left, b.Right
		if constantOperand(variable) {
			variable, literal = literal, variable
		}
		v, ok := syntax.UnwrapParens(variable).(*syntax.Variable)
		if _, known := literalText(literal); !ok || v.NameExpr != nil || !known || name != "" && v.Name != name {
			return false
		}
		name = v.Name
		literals = append(literals, literal)
		return true
	}
	if !collect(n) {
		return
	}
	held := narrowed(f, name)
	joined := pinTo(literals[0], held)
	for _, literal := range literals[1:] {
		joined = merge(joined, pinTo(literal, held))
	}
	f.setVar(name, joined)
}
