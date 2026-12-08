---
id: SocketReadZeroRejected
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# SocketReadZeroRejected

## Summary

Identify socket_read in PHP_BINARY_READ mode tested by negation or loose false equality in a branch throwing or returning false. Strict false and explicit empty string checks exclude.

## Detection

- D1. Report socket_read in PHP_BINARY_READ mode tested by negation or loose false equality in a branch throwing or returning false. Strict false and explicit empty string checks exclude.
- D1a. The mode is PHP_BINARY_READ when the builtin constant is passed as the third or `mode` argument, and also when no mode argument is passed at all, because that is the parameter default. Any other mode expression is unknown.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

- D6. A failure test must select a falsy result: count negation and loose equality with literal false, on either side, by parity. Parentheses, error suppression and the right-hand value of a plain non-reference assignment preserve the test. Compound assignments and assignment targets do not.
- D7. Require every supported path through the failure body to throw or return literal false. A conditional rejection alone is insufficient. Structured blocks and conditional branches are bounded; suspension, jumps, unsupported control flow and code too complex to analyze establish no rejection proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E1a. No report when the call spreads arguments (`...$args`) or is a first-class callable (`socket_read(...)`): the mode binding cannot be established.
- E2. Both `@custos-ignore SocketReadZeroRejected` and `@noinspection SocketReadZeroRejected` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Compare socket read failure strictly with false.`

## Fix

None. A repair requires a semantic decision or application error-handling policy.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced API exists. Do not apply extension contracts when the resolved API is unavailable. Gate syntax and version-specific behavior to the configured target.

## Examples

Finding (enable the rule explicitly when disabled by default):

```php
<?php
if (!$data = <warning descr="Compare socket read failure strictly with false.">socket_read($s, 1024, PHP_BINARY_READ)</warning>) { throw new RuntimeException(); }
```

Finding with the mode left to its binary default:

```php
<?php
function readChunk($socket) {
    if (!($chunk = socket_read($socket, 4096))) { return false; }
    return $chunk;
}
```

Valid case:

```php
<?php
$data = socket_read($s, 1024, PHP_BINARY_READ); if ($data === false) { throw new RuntimeException(); }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
