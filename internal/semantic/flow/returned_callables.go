package flow

import (
	"reflect"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/types"
)

// Returned closures publish only symbolic values, parameter metadata and sinks.
// Factory argument snapshots are supplied by each caller, never published.
type returnedCallable struct {
	pure              *pureContract
	outerParams       []pureParam
	forward           *forwardReturn
	argumentSensitive bool
	params            []index.Param
	defaults          []Value
	result            Value
	sinks             []Sink
}

type callableValue struct {
	contract *returnedCallable
	outer    []Value
}

// compactCallableValue keeps what a callable retains of value, with
// elements as its elements.
func compactCallableValue(value Value, elements *elementSet) Value {
	value = scalarSnapshot(value)
	return Value{Complete: value.Complete, Sources: value.Sources, Safe: value.Safe, ext: derived(value.ext, valueExt{record: value.record(), literal: value.literal(), elements: elements, truth: value.truth(), scalars: value.scalars()})}
}

func (e *Env) summarizeReturned(value Value, owner *scopeResult, outer int) *returnedCallable {
	expr := syntax.UnwrapParens(value.Expr)
	captures, known := owner.closures[expr]
	if !known || !value.Complete || value.replaced() || value.Invalidated != 0 || e.invocationDepth >= MaxDepth {
		return nil
	}
	params := syntax.VariableScopeParams(expr)
	if len(params) > 64 {
		return nil
	}
	contract := &returnedCallable{}
	contract.outerParams, _ = e.pureParameters(syntax.EnclosingVariableScopeIn(e.file, expr))
	seeds := map[string]Value{}
	for name, capture := range captures {
		if !capture.Complete || !capture.plain || !capture.deep || capture.replaced() || capture.Invalidated != 0 {
			return nil
		}
		seeds[name] = compactReturnedValue(capture)
	}
	lastRequired := -1
	for i, param := range params {
		if param.Default == nil {
			lastRequired = i
		}
	}
	for i, param := range params {
		if param.Var == nil || param.ByRef || param.Variadic {
			return nil
		}
		contract.params = append(contract.params, index.Param{Name: param.Var.Name, Optional: param.Default != nil && i > lastRequired})
		var initial Value
		if param.Default != nil {
			var valid bool
			initial, valid = e.closureDefault(param.Default, owner)
			if !valid {
				return nil
			}
		}
		contract.defaults = append(contract.defaults, compactReturnedValue(initial))
		seeds[param.Var.Name] = Value{Complete: true, Sources: []Source{{Kind: "parameter", Parameter: outer + i}}, Identity: param.Var.Span().Start + 1, plain: e.typed(param, false), deep: e.typed(param, true)}
	}
	previous, had := e.scopes[expr]
	e.invocationDepth++
	body := e.followSeeded(expr, nil, true, nil, seeds, nil, nil, owner.folded)
	e.invocationDepth--
	if had {
		e.scopes[expr] = previous
	} else {
		delete(e.scopes, expr)
	}
	owner.operations += body.operations
	owner.copies += body.copies
	owner.folded = body.folded
	if owner.reads != nil {
		owner.reads.addAll(body.reads)
	}
	if !body.complete || body.generator || len(body.statics) != 0 || len(body.globalNames) != 0 || owner.operations > MaxTransfers || owner.copies > MaxCopied {
		return nil
	}
	result := Value{Complete: true}
	if arrow, ok := expr.(*syntax.ArrowFunction); ok {
		result = e.constrainCallbackReturn(expr, scalarSnapshot(body.values.at(arrow.Expr)))
	} else {
		for i, value := range body.returns {
			value = e.constrainCallbackReturn(expr, scalarSnapshot(value))
			if i == 0 {
				result = scalarSnapshot(value)
			} else {
				result = merge(result, scalarSnapshot(value))
			}
		}
	}
	if !result.Complete || result.targets() != nil || result.returned() != nil {
		return nil
	}
	result = e.completedReturn(expr, body, result)
	contract.forward = e.summarizeForward(expr, body, result)
	if len(contract.outerParams) == outer {
		contract.pure = e.compilePure(expr, body, pureCaptures(expr, captures, outer), outer)
	}
	if body.runs {
		result = eraseRecordResources(result)
	} else {
		result = recordContracts(result, body, nil)
	}
	contract.argumentSensitive = body.argumentSensitive || body.runs
	contract.result = compactReturnedValue(result)
	for _, call := range body.calls {
		contract.sinks = appendSinks(contract.sinks, e.nativeSinks(call, body))
		contract.sinks = appendSinks(contract.sinks, e.Sinks(call.Node))
	}
	contract.sinks = appendSinks(contract.sinks, e.commands(syntax.VariableScopeBody(expr), body))
	return contract
}

func (e *Env) bindReturned(at syntax.Node, contract *returnedCallable, args []Value) *callableValue {
	if contract == nil {
		return nil
	}
	outer := make([]Value, len(args))
	for i, value := range args {
		if i < len(contract.outerParams) {
			p := contract.outerParams[i]
			if scalar, known := knownScalar(value); !known || !(p.nullable && scalar.k == 'n') {
				value = e.constrainType(p.typ, value, !syntax.StrictTypes(e.file) || e.internalScalarCallback(at))
			}
		}
		outer[i] = compactReturnedValue(value)
	}
	return &callableValue{contract: contract, outer: outer}
}

func (e *Env) invokeReturned(at syntax.Node, target *callableValue, list *syntax.ArgList, values []Value, f *frame, r *scopeResult) (Value, map[uint32]State, bool) {
	contract := target.contract
	r.operations += len(contract.params) + len(contract.sinks) + len(target.outer) + 1
	r.copies += len(contract.params) + len(target.outer)
	if r.operations > MaxTransfers || r.copies > MaxCopied {
		r.complete = false
		r.gap("flow-budget", at.Span())
		return Value{}, nil, false
	}
	list, values, _ = userArguments(list, contract.params, values, !contract.argumentSensitive)
	bound, seen, known := e.bindValues(list, contract.params, values, false)
	if !known {
		return Value{}, nil, false
	}
	for i, given := range seen {
		if !given {
			bound[i] = contract.defaults[i]
		}
	}
	args := append(append([]Value(nil), target.outer...), bound...)
	result := substitute(contract.result, args, true)
	forwarded, states, ok := e.pureReturn(at, contract.pure, bound, target.outer, result, f, r)
	if !ok {
		forwarded, states, ok = e.forwardedReturn(at, contract.forward, bound, f, r)
	}
	if ok {
		result = forwarded
	} else {
		result, states = e.instantiateRecord(at, result, args, f, r)
	}
	if r.closureSinks == nil {
		r.closureSinks = map[syntax.Node][]Sink{}
	}
	for _, sink := range contract.sinks {
		sink.Argument = substitute(sink.Argument, args, true)
		r.closureSinks[at] = appendSinks(r.closureSinks[at], []Sink{sink})
	}
	return result, states, true
}

func sameReturned(a, b *callableValue) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || !reflect.DeepEqual(a.contract, b.contract) || len(a.outer) != len(b.outer) {
		return false
	}
	for i, value := range a.outer {
		if !equal(value, b.outer[i]) {
			return false
		}
	}
	return true
}

func joinReturned(a, b *callableValue) *callableValue {
	if sameReturned(a, b) {
		return a
	}
	if a == nil || b == nil || !reflect.DeepEqual(a.contract, b.contract) || len(a.outer) != len(b.outer) {
		return nil
	}
	joined := &callableValue{contract: a.contract, outer: make([]Value, len(a.outer))}
	for i, value := range a.outer {
		joined.outer[i] = compactReturnedValue(merge(value, b.outer[i]))
	}
	return joined
}

func compactReturnedValue(value Value) Value {
	fuel := MaxSources
	return compactCallableValue(value, compactElements(value.elements(), MaxDepth, &fuel))
}

// Declared scalar bindings can coerce constants before a predicate observes
// them. In particular, negative floating zero becomes the truthy string "-0".
// Retain literal truth only for exact members or proven primitive conversions.
func (e *Env) constrainCallbackReturn(scope syntax.Node, value Value) Value {
	return e.constrainDeclaredValue(returnDeclaration(scope), value, !syntax.StrictTypes(e.file))
}

func (e *Env) constrainDeclaredValue(declared syntax.Expr, value Value, weak bool) Value {
	if declared == nil {
		return value
	}
	return e.constrainType(types.FromNode(declared, nil), value, weak)
}

func (e *Env) constrainType(result types.Type, value Value, weak bool) Value {
	if result.IsUnknown() || result.Has("mixed") {
		return value
	}
	if !result.Has("array") && !result.Has("iterable") {
		value.setElements(nil)
	}
	scalar, known := knownScalar(value)
	if known {
		name := "null"
		switch scalar.k {
		case 'i':
			name = "int"
		case 'f':
			name = "float"
		case 's':
			name = "string"
		case 'b':
			name = "bool"
		}
		if !result.Has(name) && !(name == "null" && result.Has("void")) {
			if len(result.Atoms()) == 1 && e.types.PHP.AtLeast(phpversion.PHP70) {
				if converted, valid := convertScalar(scalar, result.Atoms()[0], weak); valid {
					value.Expr = scalarExpression(converted)
					literal := converted
					value.edit(func(x valueExt) valueExt {
						x.literal, x.truth, x.interval, x.origins = &literal, scalarTruth(converted), nil, nil
						x.storedIdentity, x.record, x.lengthKnown = 0, nil, false
						return x
					})
					value.Identity = 0
					value.NonFalse, value.NonNull = false, false
					return value
				}
			}
			value.edit(func(x valueExt) valueExt {
				x.literal, x.truth, x.interval, x.origins, x.elements, x.lengthKnown = nil, 0, nil, nil, nil, false
				return x
			})
			value.Expr = nil
			value.Complete, value.NonFalse, value.NonNull = false, false, false
		}
	} else {
		value.setTruth(0)
	}
	return value
}
