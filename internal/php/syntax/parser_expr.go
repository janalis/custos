package syntax

import phpversion "github.com/janalis/custos/internal/php/version"

// Operator precedence levels (higher binds tighter), following
// zend_language_parser.y.
const (
	precLowest     = 1 // or
	precXor        = 2
	precAnd        = 3
	precAssign     = 4
	precTernary    = 5
	precCoalesce   = 6
	precBoolOr     = 7
	precBoolAnd    = 8
	precBitOr      = 9
	precBitXor     = 10
	precBitAnd     = 11
	precEquality   = 12
	precCompare    = 13
	precPipe       = 14
	precConcat     = 15 // PHP >= 8.0; below that '.' is additive
	precShift      = 16
	precAdditive   = 17
	precMul        = 18
	precInstanceof = 19
	precPow        = 20
)

// binPrec returns the precedence of a binary operator token.
func (p *parser) binPrec(k TokenKind) (prec int, right, ok bool) {
	prec = Precedence(k, p.ver)
	return prec, k == TCoalesce || k == TPow, prec > 0
}

// Precedence returns how tightly the binary operator op binds in PHP
// version ver (higher binds tighter; `?` stands for the ternary), 0 for a
// token that is no binary operator. Only `.` depends on the version: it
// binds as `+` and `-` do before PHP 8.0, and looser since.
func Precedence(op TokenKind, ver phpversion.Version) int {
	switch op {
	case TOr:
		return precLowest
	case TXor:
		return precXor
	case TAnd:
		return precAnd
	case TQuestion:
		return precTernary
	case TCoalesce:
		return precCoalesce
	case TBooleanOr:
		return precBoolOr
	case TBooleanAnd:
		return precBoolAnd
	case TBar:
		return precBitOr
	case TCaret:
		return precBitXor
	case TAmpersand:
		return precBitAnd
	case TIsEqual, TIsNotEqual, TIsIdentical, TIsNotIdentical, TSpaceship:
		return precEquality
	case TLess, TIsSmallerOrEqual, TGreater, TIsGreaterOrEqual:
		return precCompare
	case TPipe:
		return precPipe
	case TDot:
		if ver.Below(phpversion.PHP80) {
			return precAdditive
		}
		return precConcat
	case TSl, TSr:
		return precShift
	case TPlus, TMinus:
		return precAdditive
	case TMul, TDiv, TMod:
		return precMul
	case TInstanceof:
		return precInstanceof
	case TPow:
		return precPow
	}
	return 0
}

func (p *parser) parseExpr(min int) Expr {
	defer p.leave()
	if !p.enter() {
		return spanOf(&BadExpr{}, p.missing())
	}
	start := p.start()
	return p.parseBinaryRHS(p.parseUnary(), min, start)
}

func (p *parser) parseBinaryRHS(left Expr, min int, start uint32) Expr {
	for {
		op := p.tok()
		prec, right, ok := p.binPrec(op.Kind)
		if !ok || prec < min {
			return left
		}
		if prec == precEquality || prec == precCompare {
			if binary, ok := left.(*Binary); ok {
				if previous, _, _ := p.binPrec(binary.Op.Kind); previous == prec {
					p.errorAt(op, "comparison operators require parentheses when chained")
				}
			}
		}
		p.advance()
		switch op.Kind {
		case TQuestion:
			n := &Ternary{Cond: left, Question: Span{op.Start, op.End}}
			if c, ok := p.accept(TColon); ok {
				n.Colon = Span{c.Start, c.End}
			} else {
				n.Then = p.parseExpr(precLowest)
				c := p.expect(TColon)
				n.Colon = Span{c.Start, c.End}
			}
			// Only shorthand chains remain associative in PHP 8. Parentheses
			// and ternaries inside the middle operand have separate subtrees.
			if p.ver.AtLeast(phpversion.PHP80) {
				if previous, ok := left.(*Ternary); ok && (previous.Then != nil || n.Then != nil) {
					p.errorAt(op, "ternary operators require parentheses when chained")
				}
			}
			n.Else = p.parseExpr(precTernary + 1)
			left = fin(p, n, start)
		case TInstanceof:
			n := &Instanceof{Expr: left, Class: p.parseClassRef(false)}
			left = fin(p, n, start)
		default:
			next := prec + 1
			if right {
				next = prec
			}
			n := put(&p.slabs.sBinary, Binary{Left: left, Op: p.ref(op), Right: p.parseExpr(next)})
			left = fin(p, n, start)
		}
	}
}

func (p *parser) parseUnary() Expr {
	defer p.leave()
	if !p.enter() {
		return spanOf(&BadExpr{}, p.missing())
	}
	t := p.tok()
	start := t.Start
	switch t.Kind {
	case TExclaim:
		p.advance()
		return fin(p, &Unary{Op: p.ref(t), Expr: p.parseExpr(precInstanceof)}, start)
	case TMinus, TPlus, TTilde, TAt, TIntCast, TDoubleCast, TStringCast, TArrayCast,
		TObjectCast, TBoolCast, TUnsetCast, TVoidCast:
		p.advance()
		return fin(p, &Unary{Op: p.ref(t), Expr: p.parseExpr(precPow)}, start)
	case TInc, TDec:
		p.advance()
		operand := p.tok()
		v := p.parseUnary()
		if !isIncrementVariable(v) {
			p.errorAt(operand, "increment and decrement require a variable")
		}
		return fin(p, &IncDec{Op: p.ref(t), Prefix: true, Var: v}, start)
	case TNew:
		n := p.parseNew()
		if n.Args == nil {
			if _, anon := n.Class.(*ClassLike); !anon {
				// `new A->b`, `new A::C`, `new A[0]` are not dereferencable.
				return n
			}
		}
		return p.parsePostfix(n, start)
	case TClone:
		p.advance()
		if p.at(TLParen) && p.ver.AtLeast(phpversion.PHP85) {
			// PHP 8.5: clone is function-like, `clone($obj, $withProperties)`.
			args := p.parseArgs()
			n := &Clone{Args: args}
			bindCloneArgs(n)
			// One ordinary argument also permits the legacy unary grammar:
			// clone($object)->member clones the member, not the object.
			if len(args.Args) == 1 && p.peek(-2).Kind != TComma {
				if arg, ok := args.Args[0].(*Arg); ok && arg.Name == nil && !arg.Unpack && !arg.ByRef {
					operand := spanOf(&Paren{Expr: arg.Value}, args.Span())
					postfix := p.parsePostfix(operand, args.Span().Start)
					if postfix != operand {
						return fin(p, &Clone{Expr: postfix}, start)
					}
				}
			}
			return fin(p, n, start)
		}
		return fin(p, &Clone{Expr: p.parseUnary()}, start)
	case TPrint:
		p.advance()
		return fin(p, &Print{Expr: p.parseExpr(precAssign)}, start)
	case TYield:
		p.advance()
		n := &Yield{}
		if !p.atExprEnd() {
			v := p.parseExpr(precAssign)
			if _, ok := p.accept(TDoubleArrow); ok {
				n.Key = v
				n.Value = p.parseExpr(precAssign)
			} else {
				n.Value = v
			}
		}
		return fin(p, n, start)
	case TYieldFrom:
		p.advance()
		return fin(p, &YieldFrom{Expr: p.parseExpr(precAssign)}, start)
	case TInclude, TIncludeOnce, TRequire, TRequireOnce:
		p.advance()
		return fin(p, &Include{Keyword: p.ref(t), Expr: p.parseExpr(precLowest)}, start)
	case TThrow:
		p.advance()
		return fin(p, &Throw{Expr: p.parseExpr(precLowest)}, start)
	case TFunction, TFn:
		return p.parsePostfix(p.parseClosureLike(nil, start), start)
	case TStatic:
		if k := p.peekKind(1); k == TFunction || k == TFn {
			return p.parsePostfix(p.parseClosureLike(nil, start), start)
		}
	case TAttribute:
		attrs := p.parseAttributes()
		return p.parsePostfix(p.parseClosureLike(attrs, start), start)
	case TAmpersand:
		// By-reference marker in an unexpected place (e.g. legacy `=& new`):
		// parse the operand and keep going.
		p.errorAt(t, "unexpected '&'")
		p.advance()
		return p.parseUnary()
	}
	return p.parsePostfix(p.parsePrimary(), start)
}

// atExprEnd reports whether the current token cannot start an expression
// operand (used for bare yield).
func (p *parser) atExprEnd() bool {
	switch p.kind() {
	case TSemicolon, TCloseTag, TEOF, TRParen, TRBracket, TComma, TRBrace, TDoubleArrow, TColon, TAs:
		return true
	}
	return false
}

func isAssignable(e Expr) bool {
	switch e.(type) {
	case *Variable, *ArrayDimFetch, *PropertyFetch, *StaticPropertyFetch, *List, *Array:
		return true
	}
	return false
}

// isWritable excludes destructuring, which supports only plain assignment.
func isWritable(e Expr) bool {
	switch e.(type) {
	case *Variable, *ArrayDimFetch, *PropertyFetch, *StaticPropertyFetch:
		return true
	}
	return false
}

// isIncrementVariable follows the variable grammar, including calls that PHP
// rejects later at compile time. Destructuring and bare parentheses are not
// variables, even though they may be usable in other write contexts.
func isIncrementVariable(e Expr) bool {
	switch e.(type) {
	case *Variable, *ArrayDimFetch, *PropertyFetch, *StaticPropertyFetch,
		*FuncCall, *MethodCall, *StaticCall:
		return true
	}
	return false
}

func isDereferenceable(e Expr) bool {
	switch e.(type) {
	case *BadExpr, *IncDec:
		return false
	}
	return true
}

// requiresPostfixParentheses distinguishes grammar restrictions from runtime
// receiver validity: strings, arrays and constants may have postfix operations.
func requiresPostfixParentheses(e Expr) bool {
	switch n := e.(type) {
	case *Closure:
		return true
	case *Literal:
		return n.LitKind == LitInt || n.LitKind == LitFloat
	}
	return false
}

// parsePostfix parses member access, calls, offsets, postfix ++/-- and
// assignment after a primary expression.
func (p *parser) parsePostfix(e Expr, start uint32) Expr {
	for {
		t := p.tok()
		switch t.Kind {
		case TLBracket, TLParen, TObjectOperator, TNullsafeObjectOperator, TPaamayimNekudotayim:
			if requiresPostfixParentheses(e) {
				// Keep parsing the operation so recovery retains its children.
				p.errorAt(t, "parenthesize this expression before a postfix operation")
			}
		}
		switch t.Kind {
		case TLBracket:
			if !isDereferenceable(e) {
				return e
			}
			p.advance()
			n := put(&p.slabs.sArrayDimFetch, ArrayDimFetch{Var: e})
			if !p.at(TRBracket) {
				n.Dim = p.parseExpr(precLowest)
			}
			p.expect(TRBracket)
			e = fin(p, n, start)
		case TLBrace:
			if !p.legacyCurlyOffsets() || !isOffsetTarget(e) {
				return e
			}
			p.advance()
			n := put(&p.slabs.sArrayDimFetch, ArrayDimFetch{Var: e, Curly: true, Dim: p.parseExpr(precLowest)})
			p.expect(TRBrace)
			e = fin(p, n, start)
		case TObjectOperator, TNullsafeObjectOperator:
			p.advance()
			name := p.parseMemberName()
			nullsafe := t.Kind == TNullsafeObjectOperator
			if p.at(TLParen) {
				args := p.parseArgs()
				if nullsafe {
					p.noClosure(args, "a nullsafe call cannot create a closure")
				}
				e = fin(p, put(&p.slabs.sMethodCall, MethodCall{Var: e, Name: name, NullSafe: nullsafe, Args: args}), start)
			} else {
				e = fin(p, put(&p.slabs.sPropertyFetch, PropertyFetch{Var: e, Name: name, NullSafe: nullsafe}), start)
			}
		case TPaamayimNekudotayim:
			p.advance()
			e = p.parseStaticMember(e, start)
		case TLParen:
			e = fin(p, put(&p.slabs.sFuncCall, FuncCall{Name: e, Args: p.parseArgs()}), start)
		case TInc, TDec:
			if !isAssignable(e) {
				return e
			}
			if !isWritable(e) {
				p.errorAt(t, "increment and decrement require a variable")
			}
			p.advance()
			e = fin(p, &IncDec{Var: e, Op: p.ref(t)}, start)
		case TEqual:
			if !isAssignable(e) {
				return e
			}
			p.advance()
			n := put(&p.slabs.sAssign, Assign{Var: e, Op: p.ref(t)})
			if _, ok := p.accept(TAmpersand); ok {
				// `$a = &v` binds only a variable (or `new`): the
				// operators after it apply to the whole assignment —
				// `$a = &f() && $b` is `($a = &f()) && $b`.
				n.ByRef = true
				operand := p.tok()
				n.Value = p.parseUnary()
				_, legacyNew := n.Value.(*New)
				if !isIncrementVariable(n.Value) && !(legacyNew && (p.ver.Below(phpversion.PHP70) || p.permissive)) {
					p.errorAt(operand, "reference assignment requires a variable")
				}
				return fin(p, n, start)
			}
			n.Value = p.parseExpr(precAssign)
			return fin(p, n, start)
		default:
			if t.Kind.IsAssignOp() && isAssignable(e) {
				if !isWritable(e) {
					p.errorAt(t, "compound assignment requires a variable")
				}
				p.advance()
				n := put(&p.slabs.sAssign, Assign{Var: e, Op: p.ref(t), Value: p.parseExpr(precAssign)})
				return fin(p, n, start)
			}
			return e
		}
	}
}

// legacyCurlyOffsets reports whether `$a{0}` offsets are accepted.
func (p *parser) legacyCurlyOffsets() bool {
	return !p.inDefault && (p.permissive || p.ver.Below(phpversion.PHP80))
}

// isOffsetTarget limits legacy `$a{0}` offsets to variable-like bases.
func isOffsetTarget(e Expr) bool {
	switch e.(type) {
	case *Variable, *ArrayDimFetch, *PropertyFetch, *StaticPropertyFetch, *ConstFetch, *ClassConstFetch:
		return true
	}
	return false
}

// parseMemberName parses the name after -> / ?->.
func (p *parser) parseMemberName() Expr {
	t := p.tok()
	switch {
	case t.Kind == TString || t.Kind.IsKeyword():
		p.advance()
		return spanOf(put(&p.slabs.sIdentifier, Identifier{Value: p.text(t)}), Span{t.Start, t.End})
	case t.Kind == TVariable:
		return p.parseLegacyNameOffsets(p.parseVariableToken())
	case t.Kind == TDollar:
		return p.parseSimpleVariable()
	case t.Kind == TLBrace:
		p.advance()
		e := p.parseExpr(precLowest)
		p.expect(TRBrace)
		return e
	}
	p.errorAt(t, "expected member name, found "+p.describe(t))
	return spanOf(&BadExpr{}, p.missing())
}

// parseStaticMember parses what follows `::`.
func (p *parser) parseStaticMember(class Expr, start uint32) Expr {
	t := p.tok()
	switch {
	case t.Kind == TVariable || t.Kind == TDollar:
		v := p.parseSimpleVariable()
		name := p.parseLegacyNameOffsets(v)
		if p.at(TLParen) {
			return fin(p, put(&p.slabs.sStaticCall, StaticCall{Class: class, Name: name, Args: p.parseArgs()}), start)
		}
		property := spanOf(&StaticPropertyFetch{Class: class, Name: v}, Span{start, v.Span().End})
		if name == v {
			return property
		}
		// Without a call, C::$name[0] still indexes the static property.
		// Rebase the offsets already parsed while deciding whether this calls.
		for offset := name.(*ArrayDimFetch); ; {
			offset.base().span.Start = start
			if offset.Var == v {
				offset.Var = property
				break
			}
			offset = offset.Var.(*ArrayDimFetch)
		}
		return name
	case t.Kind == TString || t.Kind.IsKeyword():
		p.advance()
		id := spanOf(put(&p.slabs.sIdentifier, Identifier{Value: p.text(t)}), Span{t.Start, t.End})
		if p.at(TLParen) {
			return fin(p, put(&p.slabs.sStaticCall, StaticCall{Class: class, Name: id, Args: p.parseArgs()}), start)
		}
		return fin(p, put(&p.slabs.sClassConstFetch, ClassConstFetch{Class: class, Name: id}), start)
	case t.Kind == TLBrace:
		p.advance()
		e := p.parseExpr(precLowest)
		p.expect(TRBrace)
		if p.at(TLParen) {
			return fin(p, put(&p.slabs.sStaticCall, StaticCall{Class: class, Name: e, Args: p.parseArgs()}), start)
		}
		return fin(p, put(&p.slabs.sClassConstFetch, ClassConstFetch{Class: class, Name: e}), start)
	}
	p.errorAt(t, "expected member name after '::', found "+p.describe(t))
	return fin(p, put(&p.slabs.sClassConstFetch, ClassConstFetch{Class: class, Name: spanOf(&BadExpr{}, p.missing())}), start)
}

// parseSimpleVariable parses $name, $$var, ${expr}.
func (p *parser) parseSimpleVariable() Expr {
	defer p.leave()
	if !p.enter() {
		return spanOf(&BadExpr{}, p.missing())
	}
	t := p.tok()
	switch t.Kind {
	case TVariable:
		return p.parseVariableToken()
	case TDollar:
		p.advance()
		if p.at(TLBrace) {
			p.advance()
			e := p.parseExpr(precLowest)
			p.expect(TRBrace)
			return fin(p, put(&p.slabs.sVariable, Variable{NameExpr: e}), t.Start)
		}
		inner := p.parseLegacyNameOffsets(p.parseSimpleVariable())
		return fin(p, put(&p.slabs.sVariable, Variable{NameExpr: inner}), t.Start)
	}
	p.errorAt(t, "expected variable, found "+p.describe(t))
	return spanOf(&BadExpr{}, p.missing())
}

// Before PHP 7, unbraced dynamic names bind their offsets inside the name:
// $$a[0] is ${$a[0]}, and $o->$a[0] is $o->{$a[0]}.
// https://www.php.net/manual/en/migration70.incompatible.php
func (p *parser) parseLegacyNameOffsets(e Expr) Expr {
	if p.ver.AtLeast(phpversion.PHP70) {
		return e
	}
	start := e.Span().Start
	for p.at(TLBracket) || (p.at(TLBrace) && p.legacyCurlyOffsets()) {
		curly := p.advance().Kind == TLBrace
		end := TRBracket
		if curly {
			end = TRBrace
		}
		d := put(&p.slabs.sArrayDimFetch, ArrayDimFetch{Var: e, Curly: curly})
		if !p.at(end) {
			d.Dim = p.parseExpr(precLowest)
		}
		p.expect(end)
		e = fin(p, d, start)
	}
	return e
}

func (p *parser) parseArgs() *ArgList {
	start := p.start()
	p.expect(TLParen)
	n := put(&p.slabs.sArgList, ArgList{})
	// Partial function application (8.6): `?` stands for one argument and
	// `...` closes the list after other arguments.
	partial := p.ver.AtLeast(phpversion.PHP86)
	ends := func(i int) bool { k := p.peekKind(i); return k == TComma || k == TRParen }
	// The last variadic placeholder, placeholder and unpacking seen, when
	// their flag is set; kept by value so that parsing allocates nothing.
	var variadic, placeholder, unpack Token
	var hasVariadic, hasPlaceholder, hasUnpack, named bool
	for !p.at(TRParen) && !p.at(TEOF) {
		before := p.pos
		as := p.start()
		// Reported once, on the argument that follows the placeholder.
		if hasVariadic && n.Args[len(n.Args)-1].Span().Start == variadic.Start {
			p.compileErrorAt(variadic, "a variadic placeholder must be the last argument")
		}
		first := p.tok()
		positional := !((p.at(TString) || p.kind().IsKeyword()) && p.peekKind(1) == TColon)
		switch {
		case !positional:
			named = true
		case named && p.at(TEllipsis) && !ends(1):
			p.compileErrorAt(first, "arguments cannot be unpacked after a named argument")
		case named && !p.at(TEllipsis):
			p.compileErrorAt(first, "a positional argument cannot follow a named argument")
		}
		switch {
		case p.at(TEllipsis) && (p.peekKind(1) == TRParen || partial && ends(1)):
			if len(n.Args) != 0 && !partial {
				p.errorAt(p.tok(), "callable placeholders require an otherwise empty argument list")
			}
			variadic = p.advance()
			placeholder, hasVariadic, hasPlaceholder = variadic, true, true
			n.Args = append(n.Args, fin(p, &VariadicPlaceholder{}, as))
		case p.at(TEllipsis):
			unpack, hasUnpack = p.advance(), true
			n.Args = append(n.Args, fin(p, put(&p.slabs.sArg, Arg{Unpack: true, Value: p.parseExpr(precLowest)}), as))
		case partial && p.at(TQuestion) && ends(1):
			placeholder, hasPlaceholder = p.advance(), true
			n.Args = append(n.Args, fin(p, &ArgPlaceholder{}, as))
		case (p.at(TString) || p.kind().IsKeyword()) && p.peekKind(1) == TColon:
			id := p.parseIdentifier()
			p.advance()
			if partial && p.at(TQuestion) && ends(1) {
				placeholder, hasPlaceholder = p.advance(), true
				n.Args = append(n.Args, fin(p, &ArgPlaceholder{Name: id}, as))
				break
			}
			n.Args = append(n.Args, fin(p, put(&p.slabs.sArg, Arg{Name: id, Value: p.parseExpr(precLowest)}), as))
		case p.at(TAmpersand):
			p.advance()
			n.Args = append(n.Args, fin(p, put(&p.slabs.sArg, Arg{ByRef: true, Value: p.parseExpr(precLowest)}), as))
		default:
			n.Args = append(n.Args, fin(p, put(&p.slabs.sArg, Arg{Value: p.parseExpr(precLowest)}), as))
		}
		if _, ok := p.accept(TComma); !ok || p.pos == before {
			break
		}
	}
	if hasPlaceholder && hasUnpack && partial {
		later := placeholder
		if unpack.Start > later.Start {
			later = unpack
		}
		p.compileErrorAt(later, "a partial application cannot unpack arguments")
	}
	p.expect(TRParen)
	return fin(p, n, start)
}

// classRefChain continues a class reference with property, offset and
// static-property accesses (no calls); parseClassRef passes a bare name
// only when `::` follows.
func (p *parser) classRefChain(e Expr, start uint32) Expr {
	for {
		switch p.kind() {
		case TLBracket:
			p.advance()
			n := put(&p.slabs.sArrayDimFetch, ArrayDimFetch{Var: e})
			if !p.at(TRBracket) {
				n.Dim = p.parseExpr(precLowest)
			}
			p.expect(TRBracket)
			e = fin(p, n, start)
		case TLBrace:
			if !p.legacyCurlyOffsets() {
				return e
			}
			p.advance()
			n := put(&p.slabs.sArrayDimFetch, ArrayDimFetch{Var: e, Curly: true, Dim: p.parseExpr(precLowest)})
			p.expect(TRBrace)
			e = fin(p, n, start)
		case TObjectOperator, TNullsafeObjectOperator:
			ns := p.advance().Kind == TNullsafeObjectOperator
			e = fin(p, put(&p.slabs.sPropertyFetch, PropertyFetch{Var: e, Name: p.parseMemberName(), NullSafe: ns}), start)
		case TPaamayimNekudotayim:
			if k := p.peekKind(1); k != TVariable && k != TDollar {
				return e
			}
			p.advance()
			e = fin(p, &StaticPropertyFetch{Class: e, Name: p.parseSimpleVariable()}, start)
		default:
			return e
		}
	}
}

// parseClassRef parses a class reference after `new` or `instanceof`:
// a name, static/self/parent, a variable with property/offset/static-property
// chains (no calls), or a parenthesised expression.
func (p *parser) parseClassRef(forNew bool) Expr {
	t := p.tok()
	start := t.Start
	switch t.Kind {
	case TString, TNameQualified, TNameFullyQualified, TNameRelative, TStatic:
		name := p.parseName()
		if !p.at(TPaamayimNekudotayim) {
			return name
		}
		// `new A::$cls`: a static property holding the class name.
		return p.classRefChain(name, start)
	case TLParen:
		p.advance()
		e := p.parseExpr(precLowest)
		p.expect(TRParen)
		return fin(p, put(&p.slabs.sParen, Paren{Expr: e}), start)
	case TVariable, TDollar:
		return p.classRefChain(p.parseSimpleVariable(), start)
	}
	p.errorAt(t, "expected class name, found "+p.describe(t))
	if !forNew {
		// Recovery: keep the operand of instanceof as an expression.
		return p.parseUnary()
	}
	return spanOf(&BadExpr{}, p.missing())
}

func (p *parser) parseNew() *New {
	start := p.start()
	p.advance() // new
	n := &New{}
	if p.at(TClass) || p.at(TAttribute) || ((p.at(TReadonly) || p.at(TFinal) || p.at(TAbstract)) && p.peekKind(1) == TClass) {
		var attrs []*AttributeGroup
		if p.at(TAttribute) {
			attrs = p.parseAttributes()
		}
		n.Class = p.parseAnonymousClass(attrs)
		return fin(p, n, start)
	}
	n.Class = p.parseClassRef(true)
	if p.at(TLParen) {
		n.Args = p.parseArgs()
		p.noClosure(n.Args, "new cannot create a closure")
	}
	return fin(p, n, start)
}

// noClosure reports a placeholder in args where PHP cannot create a
// closure: on `new`, on a nullsafe method call and in an attribute.
func (p *parser) noClosure(args *ArgList, msg string) {
	for _, x := range args.Args {
		switch x.(type) {
		case *VariadicPlaceholder, *ArgPlaceholder:
			sp := x.Span()
			p.compileErrorAt(Token{Start: sp.Start, End: sp.End}, msg)
			return
		}
	}
}

func (p *parser) parsePrimary() Expr {
	t := p.tok()
	start := t.Start
	switch t.Kind {
	case TVariable, TDollar:
		return p.parseSimpleVariable()
	case TString, TNameQualified, TNameFullyQualified, TNameRelative:
		name := p.parseName()
		switch p.kind() {
		case TLParen:
			return fin(p, put(&p.slabs.sFuncCall, FuncCall{Name: name, Args: p.parseArgs()}), start)
		case TPaamayimNekudotayim:
			return name // class reference; handled by parsePostfix
		}
		return fin(p, put(&p.slabs.sConstFetch, ConstFetch{Name: name}), start)
	case TReadonly:
		// readonly(...) is a function call (PHP 8.2+ lexes the keyword).
		if p.peekKind(1) == TLParen {
			name := p.parseName()
			return fin(p, put(&p.slabs.sFuncCall, FuncCall{Name: name, Args: p.parseArgs()}), start)
		}
	case TStatic:
		// static::  (static closures are handled in parseUnary)
		return p.parseName()
	case TArray:
		if p.peekKind(1) == TLParen {
			return p.parseArrayLiteral(false)
		}
		return p.parseName()
	case TLBracket:
		return p.parseArrayLiteral(true)
	case TList:
		return p.parseList()
	case TLNumber:
		p.advance()
		return spanOf(put(&p.slabs.sLiteral, Literal{LitKind: LitInt, Raw: p.text(t)}), Span{t.Start, t.End})
	case TDNumber:
		p.advance()
		return spanOf(put(&p.slabs.sLiteral, Literal{LitKind: LitFloat, Raw: p.text(t)}), Span{t.Start, t.End})
	case TConstantEncapsedString:
		p.advance()
		return spanOf(put(&p.slabs.sLiteral, Literal{LitKind: LitString, Raw: p.text(t)}), Span{t.Start, t.End})
	case TDoubleQuote:
		return p.parseInterpolated(TDoubleQuote, false, false)
	case TBacktick:
		return p.parseInterpolated(TBacktick, false, true)
	case TStartHeredoc:
		return p.parseInterpolated(TEndHeredoc, true, false)
	case TIsset:
		p.advance()
		n := &Isset{}
		p.expect(TLParen)
		if p.at(TRParen) {
			p.errorAt(p.tok(), "isset requires at least one expression")
		}
		for !p.at(TRParen) && !p.at(TEOF) {
			before := p.pos
			n.Vars = append(n.Vars, p.parseExpr(precLowest))
			if _, ok := p.accept(TComma); !ok || p.pos == before {
				break
			}
		}
		p.expect(TRParen)
		return fin(p, n, start)
	case TEmpty:
		p.advance()
		p.expect(TLParen)
		n := &Empty{Expr: p.parseExpr(precLowest)}
		p.expect(TRParen)
		return fin(p, n, start)
	case TEval:
		p.advance()
		p.expect(TLParen)
		n := &Eval{Expr: p.parseExpr(precLowest)}
		p.expect(TRParen)
		return fin(p, n, start)
	case TExit:
		p.advance()
		n := &Exit{Keyword: p.ref(t)}
		if p.at(TLParen) {
			n.Args = p.parseArgs()
		}
		return fin(p, n, start)
	case TLParen:
		p.advance()
		e := p.parseExpr(precLowest)
		p.expect(TRParen)
		return fin(p, put(&p.slabs.sParen, Paren{Expr: e}), start)
	case TMatch:
		return p.parseMatch()
	case TLine, TFile, TDir, TClassC, TTraitC, TMethodC, TFuncC, TNsC, TPropertyC:
		p.advance()
		return spanOf(&MagicConst{Token: p.ref(t)}, Span{t.Start, t.End})
	}
	if t.Kind.IsKeyword() && p.peekKind(1) == TPaamayimNekudotayim {
		// Reserved words are not class names (self/parent are TString,
		// static is handled above): report, and recover as a class ref.
		p.errorAt(t, "unexpected "+p.describe(t)+" as class name")
		return p.parseName()
	}
	p.errorAt(t, "unexpected "+p.describe(t))
	if !p.atRecoveryPoint() {
		p.advance()
		return fin(p, &BadExpr{}, start)
	}
	return spanOf(&BadExpr{}, p.missing())
}

// atRecoveryPoint reports tokens that should not be swallowed by expression
// error recovery.
func (p *parser) atRecoveryPoint() bool {
	switch p.kind() {
	case TSemicolon, TCloseTag, TEOF, TRBrace, TRParen, TRBracket, TComma, TLBrace:
		return true
	}
	return false
}

func (p *parser) parseArrayItems(end TokenKind) []*ArrayItem {
	var items []*ArrayItem
	for !p.at(end) && !p.at(TEOF) {
		before := p.pos
		if p.at(TComma) {
			// Skipped slot (destructuring).
			items = append(items, nil)
			p.advance()
			continue
		}
		is := p.start()
		it := put(&p.slabs.sArrayItem, ArrayItem{})
		switch {
		case p.at(TEllipsis):
			p.advance()
			it.Unpack = true
			it.Value = p.parseExpr(precLowest)
		case p.at(TAmpersand):
			p.advance()
			it.ByRef = true
			it.Value = p.parseExpr(precLowest)
		default:
			v := p.parseExpr(precLowest)
			if _, ok := p.accept(TDoubleArrow); ok {
				it.Key = v
				if _, ok := p.accept(TAmpersand); ok {
					it.ByRef = true
				}
				it.Value = p.parseExpr(precLowest)
			} else {
				it.Value = v
			}
		}
		items = append(items, fin(p, it, is))
		if _, ok := p.accept(TComma); !ok || p.pos == before {
			break
		}
	}
	return items
}

func (p *parser) parseArrayLiteral(short bool) Expr {
	start := p.start()
	n := &Array{Short: short}
	if short {
		p.advance()
		n.Items = p.parseArrayItems(TRBracket)
		p.expect(TRBracket)
	} else {
		p.advance()
		p.expect(TLParen)
		n.Items = p.parseArrayItems(TRParen)
		p.expect(TRParen)
	}
	return fin(p, n, start)
}

func (p *parser) parseList() Expr {
	start := p.start()
	p.advance()
	p.expect(TLParen)
	n := &List{Items: p.parseArrayItems(TRParen)}
	p.expect(TRParen)
	return fin(p, n, start)
}

func (p *parser) parseMatch() Expr {
	start := p.start()
	p.advance()
	n := &Match{Cond: p.parseParenExpr()}
	p.expect(TLBrace)
	for !p.at(TRBrace) && !p.at(TEOF) {
		before := p.pos
		as := p.start()
		arm := &MatchArm{}
		if p.at(TDefault) {
			p.advance()
			p.accept(TComma)
		} else {
			for !p.at(TDoubleArrow) && !p.at(TEOF) {
				b := p.pos
				arm.Conds = append(arm.Conds, p.parseExpr(precLowest))
				if _, ok := p.accept(TComma); !ok || p.pos == b {
					break
				}
			}
		}
		p.expect(TDoubleArrow)
		arm.Body = p.parseExpr(precLowest)
		n.Arms = append(n.Arms, fin(p, arm, as))
		if _, ok := p.accept(TComma); !ok || p.pos == before {
			break
		}
	}
	p.expect(TRBrace)
	return fin(p, n, start)
}

// parseInterpolated parses "...", `...` and heredoc bodies.
func (p *parser) parseInterpolated(end TokenKind, heredoc, backtick bool) Expr {
	start := p.start()
	p.advance() // opening token
	n := &InterpolatedString{Heredoc: heredoc, Backtick: backtick}
	for !p.at(end) && !p.at(TEOF) {
		t := p.tok()
		switch t.Kind {
		case TEncapsedAndWhitespace:
			p.advance()
			n.Parts = append(n.Parts, spanOf(put(&p.slabs.sStringPart, StringPart{Raw: p.text(t)}), Span{t.Start, t.End}))
		case TVariable:
			n.Parts = append(n.Parts, p.parseEncapsVar())
		case TCurlyOpen:
			p.advance()
			part := p.parseExpr(precLowest)
			if !isIncrementVariable(part) {
				p.errorAt(t, "string interpolation requires a variable")
			}
			n.Parts = append(n.Parts, part)
			p.expect(TRBrace)
		case TDollarOpenCurlyBraces:
			ds := t.Start
			p.advance()
			if vn, ok := p.accept(TStringVarname); ok {
				var e Expr = spanOf(put(&p.slabs.sVariable, Variable{Name: p.text(vn)}), Span{vn.Start, vn.End})
				if _, ok := p.accept(TLBracket); ok {
					d := put(&p.slabs.sArrayDimFetch, ArrayDimFetch{Var: e, Dim: p.parseExpr(precLowest)})
					p.expect(TRBracket)
					e = fin(p, d, vn.Start)
				}
				p.expect(TRBrace)
				// Span covers ${...} for exact replacement ranges.
				e.base().span = Span{ds, p.lastEnd}
				n.Parts = append(n.Parts, e)
			} else {
				e := p.parseExpr(precLowest)
				p.expect(TRBrace)
				n.Parts = append(n.Parts, fin(p, put(&p.slabs.sVariable, Variable{NameExpr: e}), ds))
			}
		default:
			p.errorAt(t, "unexpected "+p.describe(t)+" in string")
			p.advance()
		}
		// Every case consumes at least its first token: no progress guard.
	}
	p.expect(end)
	if !backtick {
		allLiteral := true
		for _, part := range n.Parts {
			if _, ok := part.(*StringPart); !ok {
				allLiteral = false
				break
			}
		}
		if allLiteral && heredoc {
			return fin(p, put(&p.slabs.sLiteral, Literal{LitKind: LitString, Raw: string(p.src[start:p.lastEnd])}), start)
		}
	}
	return fin(p, n, start)
}

// parseEncapsVar parses $var, $var[..], $var->prop inside strings.
func (p *parser) parseEncapsVar() Expr {
	start := p.start()
	var e Expr = p.parseVariableToken()
	switch p.kind() {
	case TLBracket:
		p.advance()
		d := put(&p.slabs.sArrayDimFetch, ArrayDimFetch{Var: e})
		t := p.tok()
		switch t.Kind {
		case TNumString, TString:
			p.advance()
			kind := LitString
			if t.Kind == TNumString {
				kind = LitInt
			}
			d.Dim = spanOf(put(&p.slabs.sLiteral, Literal{LitKind: kind, Raw: p.text(t)}), Span{t.Start, t.End})
		case TVariable:
			d.Dim = p.parseVariableToken()
		case TMinus:
			p.advance()
			num := p.expect(TNumString)
			d.Dim = spanOf(put(&p.slabs.sLiteral, Literal{LitKind: LitInt, Raw: string(p.src[t.Start:num.End])}), Span{t.Start, num.End})
		default:
			p.errorAt(t, "invalid string offset")
		}
		p.expect(TRBracket)
		e = fin(p, d, start)
	case TObjectOperator, TNullsafeObjectOperator:
		ns := p.advance().Kind == TNullsafeObjectOperator
		name := p.tok()
		p.expect(TString)
		id := spanOf(put(&p.slabs.sIdentifier, Identifier{Value: p.text(name)}), Span{name.Start, name.End})
		e = fin(p, put(&p.slabs.sPropertyFetch, PropertyFetch{Var: e, Name: id, NullSafe: ns}), start)
	}
	return e
}

// bindCloneArgs keeps compatibility aliases without losing argument metadata.
// Unpacking prevents a reliable static binding, including preceding arguments.
func bindCloneArgs(n *Clone) {
	if n.Args.Partial() { // clone(...), clone(?, $with): a closure, nothing is cloned
		return
	}
	position := 0
	for _, value := range n.Args.Args {
		arg := value.(*Arg) // placeholders made the list partial above
		if arg.Unpack {
			n.Expr, n.With = nil, nil
			return
		}
		name := ""
		if arg.Name != nil {
			name = arg.Name.Value
		} else {
			switch position {
			case 0:
				name = "object"
			case 1:
				name = "withProperties"
			}
			position++
		}
		switch name {
		case "object":
			n.Expr = arg.Value
		case "withProperties":
			n.With = arg.Value
		}
	}
}
