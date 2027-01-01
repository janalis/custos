---
id: NeverFunctionFallsThrough
group: Probable bugs
kind: semantic
needs: [names, types, flow]
php: { min: "8.1", max: "" }
---

# NeverFunctionFallsThrough

## Summary

Terminate every path in the never function.

## Detection

- D1. For a function, method or closure with resolved builtin never return type, report its return type when a reachable path reaches the closing brace. Use bounded control-flow proof, recognizing throw, exit/die, unconditional infinite loops and calls with a resolved never return type. These end a path wherever they stand: in every branch of an `if`, a `switch` with a default or a `try` with its catches, in a `finally`, or in the body of a `do`-`while` loop, which always runs once. An explicit return is already illegal and is not this fall-through finding.
- D2. Resolve builtin functions, classes, constants and methods, including imported aliases and supported named arguments. Follow facts within one lexical scope and use resolved declarations when available; never infer intent from identifiers or comments.
- D3. Emit one finding per violating operation. Flow facts require a reachable path with no intervening mutation, escaped alias, unknown call involving the tracked value or code too complex to analyze. Uncertain facts cannot prove a violation.

## Exceptions (no report)

- E1. Exclude unreachable closing braces, unknown control-flow summaries and code too complex to analyze. A conditional throw proves termination only on its throwing branch.
- E2. Exclude shadowed builtin symbols, unresolved required types, incomplete syntax and unsupported PHP versions. Both `@custos-ignore NeverFunctionFallsThrough` and `@noinspection NeverFunctionFallsThrough` suppress this inspection.
- E3. A `while`, `do`-`while` or `for` loop is not proven to end when its condition (the last one of a `for`) is a known truthy value such as `1`, or is built only from literals, constants and operators, such as `!false` or `1 === 1`, whose value the rule does not evaluate. The function is then not reported. A loop whose condition is known falsy, or reads a variable or the result of a call, can still end and does not prevent the report.

## Report

- Range: the complete violating call/expression unless Detection specifies an attribute, return type, header or iterable expression.
- Severity: error.
- Enabled by default: true.
- Message: `Terminate every path in the never function.`

## Fix

None. Choosing a repair requires runtime information, error-handling policy or a semantic decision.

All edits use exact byte ranges, preserve comments and evaluation order, and require syntax supported by the target PHP version. A fix must never add an evaluation or silently change unrelated arguments.

## Options

None.

## PHP versions

Minimum PHP 8.1. Apply only where the referenced language features and builtin/extension APIs exist. API-specific later syntax or behavior is gated as described in Detection.

## Examples

Finding:

```php
<?php
function halt(bool $stop): <error descr="Terminate every path in the never function.">never</error> { if ($stop) { exit; } }
```

Valid case:

```php
<?php
function halt(): never { throw new RuntimeException(); }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
