---
id: InverseTrigInvalidRealDomain
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# InverseTrigInvalidRealDomain

## Summary

Keep the inverse trigonometric argument within minus one and one.

## Detection

- D1. asin or acos receives a proven real numeric argument less than -1 or greater than 1. Exclude unknown/non-numeric inputs.
- D2. Resolve builtin functions, extension classes, constants and method receivers, including aliases and supported named arguments. Inspect reachable operations in one lexical scope with bounded local flow.
- D3. Emit one finding per violating operation. Never infer policy from names or comments. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Exclude shadowed or unresolved symbols, incomplete code, unknown required constants, ambiguous receiver identity and unsupported versions. Reassignment, escaping aliases, and unknown calls invalidate dependent flow facts.
- E3. A variable argument is proven only when its value at the call is known: the literal assigned to it, directly or through copies, advanced by any `++`, `--`, `+=` or `-=` with a known operand. Anything else that may have replaced the value before the call runs makes it unknown: another assignment on some path, a `foreach`, `catch`, destructuring, `global` or `static` binding, `extract()`, `eval` or an include, and a write through a reference to it (a closure capturing it by reference, an array item, a reference assignment or parameter) once code that can use that reference has run. In a loop around the call, such a write placed after the call counts too. A write that runs only after the call, and what another function or closure does to its own variable of the same name, do not matter.
- E2. Both @custos-ignore InverseTrigInvalidRealDomain and @noinspection InverseTrigInvalidRealDomain suppress this native rule.

## Report

- Range: the complete violating expression or call identified by D1; source-to-use findings highlight the final unsafe use, except where D1 specifies the producer.
- Severity: warning.
- Enabled by default: true.
- Message: `Keep the inverse trigonometric argument within minus one and one.`

## Fix

None. A safe repair requires choosing values, error handling, or application behavior.

## Options

None.

## PHP versions

Apply on every supported PHP version only where the extension API and syntax exist.  Do not flag API unavailability through this rule.

## Examples

```php
<?php
$n = <warning descr="Keep the inverse trigonometric argument within minus one and one.">asin(1.25)</warning>;
```

Valid case:

```php
<?php
$n = asin(0.25);
```

A counter that only starts outside the domain is not reported:

```php
<?php
$ratio = 2;
$ratio--;
$n = asin($ratio);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
