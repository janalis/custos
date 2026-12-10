package semanticquery

import (
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/types"
)

// NativeConstruction resolves an unchanged locally constructed object.
func NativeConstruction(ctx *analysis.Context, e syntax.Expr, class string) *syntax.New {
	v, ok := NativeLocalValue(ctx, e).(*syntax.New)
	if !ok {
		return nil
	}
	n, ok := v.Class.(*syntax.Name)
	if !ok {
		return nil
	}
	fqn := ctx.Names().Class(n.Value, n.Span().Start)
	c := ctx.Index().Class(fqn, ctx.PHP)
	if c == nil || !c.Avail.In(ctx.PHP) || !strings.HasPrefix(c.File, "stubs/") || !strings.EqualFold(fqn, class) {
		return nil
	}
	return v
}

// NativeNewClass resolves the declaration instantiated by a lexical class name
// or a proven constant class string. Dynamic and ambiguous names stay unknown.
func NativeNewClass(ctx *analysis.Context, n *syntax.New) *index.Class {
	if name, ok := n.Class.(*syntax.Name); ok {
		if strings.EqualFold(name.Value, "self") {
			return nativeSelfClass(ctx, n)
		}
		return nativeAvailableClass(ctx, ctx.Names().Class(name.Value, name.Span().Start))
	}
	if name, ok := astquery.QuotedStringValue(NativeLocalValue(ctx, n.Class)); ok {
		return nativeAvailableClass(ctx, strings.TrimPrefix(name, `\`))
	}
	return nil
}

// nativeSelfClass resolves `self` written directly in a method body of a named
// class, interface or enum. A closure can be rebound to another class, a
// trait or anonymous class has no single declaration to instantiate, and a
// parameter default or attribute argument is not evaluated where it stands.
func nativeSelfClass(ctx *analysis.Context, at syntax.Node) *index.Class {
	for p := at.Parent(); p != nil; p = p.Parent() {
		switch p := p.(type) {
		case *syntax.Closure, *syntax.ArrowFunction, *syntax.Function, *syntax.Param, *syntax.Attribute:
			return nil
		case *syntax.ClassLike:
			if p.Name == nil || p.ClassKind == syntax.KindTrait {
				return nil
			}
			return nativeAvailableClass(ctx, ctx.Types().ClassFQN(p))
		}
	}
	return nil
}

// NativeSameValue establishes object identity without source-name comparisons.
func NativeSameValue(ctx *analysis.Context, a, b syntax.Expr) bool {
	if a == nil || b == nil {
		return false
	}
	x, y := ctx.Flow().Value(a), ctx.Flow().Value(b)
	if x.Complete && y.Complete && x.Identity != 0 && x.Identity == y.Identity && x.Invalidated == y.Invalidated {
		return true
	}
	// The lexical scan names the producer; it does not see a call that may
	// have assigned a static local between the two reads.
	av, bv := NativeLocalValue(ctx, a), NativeLocalValue(ctx, b)
	return av != nil && av == bv && !nativeStaticReplaced(ctx, a, b, x, y)
}

// NativeAttributeFlags resolves the independently declared attribute contract.
func NativeAttributeFlags(ctx *analysis.Context, a *syntax.Attribute) (string, int64, bool) {
	fqn := ctx.Names().Class(a.Name.Value, a.Name.Span().Start)
	if flags, ok := BuiltinAttributeTargets(ctx, fqn); ok {
		return fqn, flags, true
	}
	d := ClassDecl(ctx.File, ctx.Index().Class(fqn, ctx.PHP))
	if d == nil {
		return fqn, 0, false
	}
	for _, g := range d.Attrs {
		for _, mark := range g.Attrs {
			name := ctx.Names().Class(mark.Name.Value, mark.Name.Span().Start)
			c := ctx.Index().Class(name, ctx.PHP)
			if !strings.EqualFold(name, "Attribute") || c == nil || !strings.HasPrefix(c.File, "stubs/") {
				continue
			}
			arg := CallArgument(mark.Args, 0, "flags")
			if arg == nil {
				if ctx.PHP.AtLeast(phpversion.PHP85) {
					return fqn, 127, true
				}
				return fqn, 63, true
			}
			n, ok := NativeContractInt(ctx, arg)
			return fqn, n, ok
		}
	}
	return fqn, 0, false
}

// builtinTargets are the targets of PHP's own attributes, as PHP declares
// them from each version on (newest first): their stubs carry the newest
// version's only, and PHP checks them when it compiles the declaration.
var builtinTargets = map[string][]struct {
	since phpversion.Version
	flags int64
}{
	"attribute":               {{phpversion.PHP80, 1}},
	"returntypewillchange":    {{phpversion.PHP81, 4}},
	"allowdynamicproperties":  {{phpversion.PHP82, 1}},
	"sensitiveparameter":      {{phpversion.PHP82, 32}},
	"override":                {{phpversion.PHP86, 4 | 8 | 16}, {phpversion.PHP85, 4 | 8}, {phpversion.PHP83, 4}},
	"deprecated":              {{phpversion.PHP85, 1 | 2 | 4 | 16 | 64}, {phpversion.PHP84, 2 | 4 | 16}},
	"nodiscard":               {{phpversion.PHP85, 2 | 4}},
	"delayedtargetvalidation": {{phpversion.PHP85, 127}},
}

// BuiltinAttributeTargets returns the targets of PHP's own attribute class
// fqn at the configured version; false for any other class.
func BuiltinAttributeTargets(ctx *analysis.Context, fqn string) (int64, bool) {
	c := ctx.Index().Class(fqn, ctx.PHP)
	if c == nil || !strings.HasPrefix(c.File, "stubs/") {
		return 0, false
	}
	for _, t := range builtinTargets[strings.ToLower(strings.TrimPrefix(fqn, `\`))] {
		if ctx.PHP.AtLeast(t.since) {
			return t.flags, true
		}
	}
	return 0, false
}

// NativeReflectionTarget resolves a known reflected callable declaration.
func NativeReflectionTarget(ctx *analysis.Context, e syntax.Expr) ([]index.Param, string, bool) {
	if c := NativeConstruction(ctx, e, "ReflectionFunction"); c != nil {
		name, ok := NativeString(ctx, CallArgument(c.Args, 0, "function"))
		if !ok {
			return nil, "", false
		}
		f := ctx.Index().Function(strings.TrimPrefix(name, `\`), ctx.PHP)
		if f != nil {
			return f.Params, f.Return, true
		}
		return nil, "", false
	}
	if c := NativeConstruction(ctx, e, "ReflectionMethod"); c != nil {
		target := CallArgument(c.Args, 0, "objectOrMethod")
		name, ok := NativeString(ctx, CallArgument(c.Args, 1, "method"))
		if !ok {
			return nil, "", false
		}
		class, ok := NativeString(ctx, target)
		if !ok {
			classes := ctx.Types().Native().TypeOf(target).Classes()
			if len(classes) != 1 {
				return nil, "", false
			}
			class = classes[0]
		}
		m := ctx.Index().FindMethod(class, name, ctx.PHP)
		if m != nil {
			return m.Params, m.Return, true
		}
	}
	return nil, "", false
}

// NativeFixedArraySize computes an exact local fixed-array bound.
func NativeFixedArraySize(ctx *analysis.Context, e syntax.Expr, at syntax.Node) (int64, bool) {
	var size int64
	known := false
	if c := NativeConstruction(ctx, e, "SplFixedArray"); c != nil {
		arg, state := CallArgumentBinding(c.Args, 0, "size")
		if state == ArgumentMissing {
			size = 0
			known = true
		} else {
			size, known = NativeInt(ctx, arg)
		}
	} else if c, ok := NativeValue(ctx, e).(*syntax.StaticCall); ok {
		cl, cok := c.Class.(*syntax.Name)
		method, mok := c.Name.(*syntax.Identifier)
		if cok && mok && strings.EqualFold(ctx.Names().Class(cl.Value, cl.Span().Start), "SplFixedArray") && strings.EqualFold(method.Value, "fromArray") {
			entries, ok := NativeArrayEntries(ctx, CallArgument(c.Args, 0, "array"))
			if !ok {
				return 0, false
			}
			if keep, state := CallArgumentBinding(c.Args, 1, "preserveKeys"); state != ArgumentMissing {
				v, k := NativeTruth(ctx, keep)
				if !k {
					return 0, false
				}
				if !v {
					size = int64(len(entries))
					known = true
				}
			}
			if !known {
				known = true
				for key := range entries {
					if !strings.HasPrefix(key, "i:") {
						return 0, false
					}
					i, err := strconv.ParseInt(key[2:], 10, 64)
					if err != nil || i < 0 {
						return 0, false
					}
					if i >= size {
						size = i + 1
					}
				}
			}
		}
	}
	if !known || size < 0 {
		return 0, false
	}
	for _, c := range nativeMethodStateCalls(ctx, at, e, "setSize") {
		size, known = NativeInt(ctx, CallArgument(c.Args, 0, "size"))
		if !known || size < 0 {
			return 0, false
		}
	}
	return size, true
}

// NativeStreamMode proves a guarded successful local fopen mode.
func NativeStreamMode(ctx *analysis.Context, h, at syntax.Expr) (string, bool) {
	c, ok := NativeValue(ctx, h).(*syntax.FuncCall)
	if !ok || !NativeBuiltin(ctx, c, "fopen") {
		return "", false
	}
	mode, known := NativeString(ctx, CallArgument(c.Args, 1, "mode"))
	if !known || mode == "" {
		return "", false
	}
	if path, k := NativeString(ctx, CallArgument(c.Args, 0, "filename")); k && strings.Contains(path, "://") && !strings.HasPrefix(path, "file://") && !strings.HasPrefix(path, "php://memory") && !strings.HasPrefix(path, "php://temp") {
		return "", false
	}
	if path, known := NativeString(ctx, CallArgument(c.Args, 0, "filename")); known && (strings.HasPrefix(path, "php://memory") || strings.HasPrefix(path, "php://temp")) {
		if strings.Contains(mode, "a") {
			mode = "a+"
		} else if strings.ContainsAny(mode, "w+") {
			mode = "w+"
		} else {
			mode = "r"
		}
	}
	if !ctx.Flow().Value(h).NonFalse && !NativeFailureExcluded(ctx, h, types.Of("resource", "false"), "false") {
		return "", false
	}
	if len(NativeStreamCalls(ctx, at, h, "fclose")) > 0 {
		return "", false
	}
	return mode, true
}

// NativeCallSucceeded reports whether call c (a function or method call) is
// known to have succeeded at at: the conditions on that very call guarding at
// rule its failure out. fseek fails with -1 rather than false: its result
// must be known to be 0.
func NativeCallSucceeded(ctx *analysis.Context, c, at syntax.Expr) bool {
	if NativeLabeled(ctx, at) {
		return false
	}
	if f, ok := c.(*syntax.FuncCall); ok && NativeBuiltinName(ctx, f) == "fseek" {
		return ctx.Types().Native().CallResultAsAt(c, at, types.Ints(types.IntRange{Lo: -1, Hi: 0})).IntsOnly(0, 0)
	}
	t := ctx.Types().Native().CallResultAt(c, at)
	return !t.IsUnknown() && !MayHoldAtom(t, "false")
}

// NativeStreamCalls includes guarded stream operations preceding the use.
func NativeStreamCalls(ctx *analysis.Context, at, h syntax.Expr, names ...string) []*syntax.FuncCall {
	var out []*syntax.FuncCall
	scope := syntax.EnclosingVariableScopeIn(ctx.File, at)
	for _, event := range ContractEvents(ctx, scope) {
		if event.Span().Start >= at.Span().Start {
			break
		}
		c, ok := event.(*syntax.FuncCall)
		if !ok || c.Span().End >= at.Span().Start || (!NativeDominates(c, at) && !NativeCallSucceeded(ctx, c, at)) || !NativeSameValue(ctx, CallArgument(c.Args, 0, "stream"), h) {
			continue
		}
		for _, name := range names {
			if NativeBuiltin(ctx, c, name) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// NativeCSVSignature identifies the separator slot of each resolved CSV API.
func NativeCSVSignature(ctx *analysis.Context, n syntax.Node) (*syntax.ArgList, int, string, bool) {
	if c, ok := n.(*syntax.FuncCall); ok {
		switch NativeBuiltinName(ctx, c) {
		case "fgetcsv":
			return c.Args, 2, "separator", true
		case "fputcsv":
			return c.Args, 2, "separator", true
		case "str_getcsv":
			return c.Args, 1, "separator", true
		}
		return nil, 0, "", false
	}
	if c, ok := n.(*syntax.MethodCall); ok {
		for _, name := range []string{"fgetcsv", "fputcsv", "setCsvControl"} {
			if NativeMethod(ctx, c, "SplFileObject", name) {
				pos := 0
				if name == "fputcsv" {
					pos = 1
				}
				return c.Args, pos, "separator", true
			}
		}
	}
	return nil, 0, "", false
}

// NativeContractInt includes resolved integer class constants and flag unions.
func NativeContractInt(ctx *analysis.Context, e syntax.Expr) (int64, bool) {
	if b, ok := syntax.UnwrapParens(e).(*syntax.Binary); ok && b.Op.Kind == syntax.TBar {
		l, lk := NativeContractInt(ctx, b.Left)
		r, rk := NativeContractInt(ctx, b.Right)
		return l | r, lk && rk
	}
	if v, k := NativeInt(ctx, e); k {
		return v, true
	}
	v := NativeValue(ctx, e)
	if v == nil {
		v = e
	}
	if b, ok := v.(*syntax.Binary); ok && b.Op.Kind == syntax.TBar {
		l, lk := NativeContractInt(ctx, b.Left)
		r, rk := NativeContractInt(ctx, b.Right)
		return l | r, lk && rk
	}
	if c, ok := v.(*syntax.ClassConstFetch); ok {
		cl, ok := c.Class.(*syntax.Name)
		name, nok := c.Name.(*syntax.Identifier)
		if ok && nok {
			decl := ctx.Index().FindConst(ctx.Names().Class(cl.Value, cl.Span().Start), name.Value, ctx.PHP)
			if decl != nil {
				owner := ctx.Index().Class(ctx.Names().Class(cl.Value, cl.Span().Start), ctx.PHP)
				if owner != nil && strings.EqualFold(owner.FQN, "Attribute") && strings.HasPrefix(owner.File, "stubs/") && ctx.PHP.Below(phpversion.PHP85) {
					switch name.Value {
					case "IS_REPEATABLE":
						return 64, true
					case "TARGET_ALL":
						return 63, true
					case "TARGET_CONSTANT":
						return 0, false
					}
				}
				n, err := strconv.ParseInt(decl.Value, 10, 64)
				return n, err == nil
			}
		}
	}
	return 0, false
}

// NativeLocalValue recovers direct local assignments for lvalues and dynamic
// callees omitted by the general value graph. It rejects ambiguous writes,
// by-reference aliases and calls that may replace the tracked variable.
func NativeLocalValue(ctx *analysis.Context, e syntax.Expr) syntax.Expr {
	return nativeLocalValue(ctx, e, "", nil)
}

// nativeLocalValue never yields a partial application: the variable then
// holds a closure, whichever write the lexical scan recovered.
func nativeLocalValue(ctx *analysis.Context, e syntax.Expr, failure string, produced func(syntax.Expr) bool) syntax.Expr {
	if v := nativeLocalValueOf(ctx, e, failure, produced); !nativePartial(v) {
		return v
	}
	return nil
}

func nativeLocalValueOf(ctx *analysis.Context, e syntax.Expr, failure string, produced func(syntax.Expr) bool) syntax.Expr {
	if ctx.Flow().ProducerBudgetExceeded(e) || ctx.Flow().CompressedOrigins(e) {
		return nil
	}
	known := NativeValue(ctx, e)
	variable, ok := syntax.UnwrapParens(e).(*syntax.Variable)
	if !ok {
		if known != nil {
			return known
		}
		return e
	}
	// A resolved variable has exactly one producer. An unrelated known value
	// cannot hide a later producer, so do not scan its lexical write history.
	if produced != nil && known != nil {
		if produced(known) {
			return known
		}
		return nil
	}
	if result := nativeUnguardedResult(ctx, e, failure, produced); result != nil {
		return result
	}
	// Every result the inspection asks about is guarded on its own path:
	// what the other assignments left is not its concern.
	if reaching, single := ctx.Flow().Reaching(e); produced != nil && !single && len(reaching) > 0 {
		return nil
	}
	scope := syntax.EnclosingVariableScopeIn(ctx.File, e)
	facts := nativeContractScope(ctx, scope)
	var value syntax.Expr
	writes := 0
	from := uint32(0)
	scan := func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok {
			if v, ok := a.Var.(*syntax.Variable); ok && v.Name == variable.Name {
				if a.Value.Span().End >= e.Span().Start {
					return true
				}
				from = a.Span().End
				// An assignment written inside a condition does not dominate
				// syntactically; it does when the flow resolves the read to it.
				if a.ByRef || a.Op.Kind != syntax.TEqual || !NativeDominates(a, e) && (known == nil || NativeUnsilenced(a.Value) != known) {
					value = nil
					writes++
					return true
				}
				value = a.Value
				writes++
			}
		}
		if call, ok := n.(*syntax.MethodCall); ok && call.Span().End < e.Span().Start {
			if receiver, ok := call.Var.(*syntax.Variable); ok && receiver.Name == variable.Name {
				classes := ctx.TypeOf(call.Var).Classes()
				builtin := false
				if len(classes) == 1 {
					if method, ok := call.Name.(*syntax.Identifier); ok {
						decl := ctx.Index().FindMethod(classes[0], method.Value, ctx.PHP)
						builtin = decl != nil && decl.Builtin
					}
				}
				if !builtin {
					value = nil
				}
			}
		}

		return true
	}
	for _, event := range facts.nodes {
		if event.Span().Start >= e.Span().Start {
			break
		}
		scan(event)
	}
	if writes == 0 {
		return known
	}
	// The scan reads plain assignments only; any other write of the variable
	// after the selected one leaves its value unknown.
	// Element writes change an array or a string, not the object a variable holds.
	content := false
	switch value.(type) {
	case *syntax.Array, *syntax.Literal, *syntax.InterpolatedString:
		content = true
	}
	// Code the flow does not follow (a callee that may write the globals
	// table) may have replaced the value since.
	if value == nil || facts.localWrites(ctx, scope).rewritten(variable.Name, from, e.Span().Start, content) || ctx.Flow().Replaced(e) {
		return nil
	}
	if v, ok := value.(*syntax.Variable); ok {
		return nativeLocalValue(ctx, v, failure, produced)
	}
	return NativeUnsilenced(value)
}

// nativeUnguardedResult handles a variable several assignments reach: across
// a loop back-edge, or after a reassignment on some path only. It returns the
// first reaching call result that no guard on its own path separates from its
// failure value; a guard written before another assignment does not vouch for
// that assignment. nil when one assignment reaches the read, or when every
// reaching call result is guarded on its path. failure names the value the
// asking inspection is about; without one, a function result fails with false
// when its declared type can be false, with null otherwise, and a result of
// unknown type is guarded by either exclusion. produced, when given, names
// the call results the asking inspection is about: the others are passed over.
func nativeUnguardedResult(ctx *analysis.Context, e syntax.Expr, failure string, produced func(syntax.Expr) bool) syntax.Expr {
	reaching, single := ctx.Flow().Reaching(e)
	if single {
		return nil
	}
	for _, origin := range reaching {
		result := NativeUnsilenced(origin.Expr)
		if produced != nil && !produced(result) {
			continue
		}
		fails, null := failure == "false", failure == "null"
		switch call := result.(type) {
		case *syntax.FuncCall:
			if callee := ctx.Types().ResolveFunction(call); callee != nil && failure == "" {
				declared := "|" + strings.ToLower(callee.Return) + "|"
				fails = strings.Contains(declared, "|false|")
				null = !fails && (strings.Contains(declared, "|null|") || strings.HasPrefix(declared, "|?"))
			}
		case *syntax.MethodCall, *syntax.StaticCall:
		default:
			continue
		}
		if fails && !origin.NonFalse || null && !origin.NonNull || !fails && !null && !origin.NonFalse && !origin.NonNull {
			return result
		}
	}
	return nil
}

type nativeContractEventKey struct{ scope syntax.Node }

// nativeContractFacts are the lexical facts of one variable scope: its state
// events in source order and, once a query needs them, every place a local
// may be written.
type nativeContractFacts struct {
	nodes  []syntax.Node
	mu     sync.Mutex
	ready  atomic.Bool
	writes nativeLocalWrites
}

// localWrites indexes the scope's writes on first use. Most scopes never ask,
// and a later query reads the finished index without locking or allocating.
func (f *nativeContractFacts) localWrites(ctx *analysis.Context, scope syntax.Node) *nativeLocalWrites {
	if f.ready.Load() {
		return &f.writes
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.ready.Load() {
		f.writes.index(ctx, scope)
		f.ready.Store(true)
	}
	return &f.writes
}

// ContractEvents is ScopeCallEvents for scope itself: its assignments,
// unsets and calls, cached once per scope; none past 512, so larger scopes
// establish no local facts rather than being scanned again.
func ContractEvents(ctx *analysis.Context, scope syntax.Node) []syntax.Node {
	return nativeContractScope(ctx, scope).nodes
}

func nativeContractScope(ctx *analysis.Context, scope syntax.Node) *nativeContractFacts {
	return ctx.File.Memo(nativeContractEventKey{scope}, func() any {
		facts := &nativeContractFacts{nodes: []syntax.Node{}}
		visit := func(n syntax.Node) bool {
			if n != scope && syntax.IsVariableScope(n) {
				return false
			}
			switch x := n.(type) {
			case *syntax.Assign, *syntax.Unset:
				facts.nodes = append(facts.nodes, n)
			case *syntax.FuncCall:
				if !x.Args.Partial() { // `f(...)`, `f(?, 1)` call nothing; calling the closure is its own event
					facts.nodes = append(facts.nodes, n)
				}
			case *syntax.MethodCall:
				if !x.Args.Partial() {
					facts.nodes = append(facts.nodes, n)
				}
			}
			return true
		}
		if scope == nil {
			syntax.InspectFile(ctx.File, visit)
		} else {
			syntax.Inspect(scope, visit)
		}
		if len(facts.nodes) > 512 {
			facts.nodes = nil
		}
		return facts
	}).(*nativeContractFacts)
}

// nativeMethodStateCalls returns direct local method effects on the same
// proven allocation, including factory allocations without graph identities.
func nativeMethodStateCalls(ctx *analysis.Context, at syntax.Node, e syntax.Expr, names ...string) []*syntax.MethodCall {
	var out []*syntax.MethodCall
	for _, n := range ContractEvents(ctx, syntax.EnclosingVariableScopeIn(ctx.File, at)) {
		if n.Span().Start >= at.Span().Start {
			break
		}
		c, ok := n.(*syntax.MethodCall)
		if !ok {
			continue
		}
		id, known := c.Name.(*syntax.Identifier)
		if !known || !NativeDominates(c, at) || !NativeSameValue(ctx, e, c.Var) {
			continue
		}
		for _, name := range names {
			if strings.EqualFold(id.Value, name) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// nativeAvailableClass keeps best-effort index candidates out of runtime
// contracts when the configured PHP version cannot provide the class.
func nativeAvailableClass(ctx *analysis.Context, name string) *index.Class {
	c := ctx.Index().Class(name, ctx.PHP)
	if c != nil && !c.Avail.In(ctx.PHP) {
		return nil
	}
	return c
}

// NativeFailureFlowOnly reports reads whose producer paths must be checked by
// flow instead of a lexical guard or the inferred type of an earlier write.
func NativeFailureFlowOnly(ctx *analysis.Context, e syntax.Expr) bool {
	if NativeLabeled(ctx, e) {
		return true
	}
	reaching, single := ctx.Flow().Reaching(e)
	return ctx.Flow().CompressedOrigins(e) || !single && len(reaching) > 0
}

// NativeLocalBuiltinResult follows an unguarded result of a finite resolved
// native callable contract (function name, or Class::method).
func NativeLocalBuiltinResult(ctx *analysis.Context, e syntax.Expr, failure string, names ...string) syntax.Expr {
	results := NativeLocalBuiltinResults(ctx, e, failure, names...)
	if len(results) > 0 {
		return results[0]
	}
	return nil
}

// NativeLocalBuiltinResults returns all eligible native producer witnesses.
// Argument-sensitive contracts are individually retained, allowing consumers
// to examine every candidate before choosing one.
func NativeLocalBuiltinResults(ctx *analysis.Context, e syntax.Expr, failure string, names ...string) []syntax.Expr {
	if ctx.Flow().ProducerBudgetExceeded(e) {
		return nil
	}
	matches := func(result syntax.Expr) bool { return nativeBuiltinContract(ctx, result, names) }
	reaching, single := ctx.Flow().Reaching(e)
	if !single && len(reaching) > 0 {
		var results []syntax.Expr
		for _, origin := range reaching {
			result := NativeUnsilenced(origin.Expr)
			if matches(result) && ((failure == "false" && !origin.NonFalse) || (failure == "null" && !origin.NonNull)) {
				results = append(results, result)
			}
		}
		return results
	}
	result := nativeLocalValue(ctx, e, failure, matches)
	if result == nil || !matches(result) {
		return nil
	}
	return []syntax.Expr{result}
}

func nativeBuiltinContract(ctx *analysis.Context, result syntax.Expr, names []string) bool {
	if nativePartial(result) {
		return false
	}
	if call, ok := result.(*syntax.FuncCall); ok {
		key := NativeBuiltinName(ctx, call)
		for _, name := range names {
			if strings.EqualFold(key, name) && key != "" {
				return true
			}
		}
		return false
	}
	for _, contract := range names {
		class, method, qualified := strings.Cut(contract, "::")
		if !qualified {
			continue
		}
		switch call := result.(type) {
		case *syntax.MethodCall:
			if id, ok := call.Name.(*syntax.Identifier); ok && strings.EqualFold(id.Value, method) && NativeMethod(ctx, call, class, method) {
				return true
			}
		case *syntax.StaticCall:
			name, named := call.Class.(*syntax.Name)
			id, methodNamed := call.Name.(*syntax.Identifier)
			if named && methodNamed && strings.EqualFold(id.Value, method) && strings.EqualFold(ctx.Names().Class(name.Value, name.Span().Start), class) {
				decl := ctx.Index().FindMethod(class, method, ctx.PHP)
				if decl != nil && decl.Builtin && decl.Avail.In(ctx.PHP) {
					return true
				}
			}
		}
	}
	return false
}
