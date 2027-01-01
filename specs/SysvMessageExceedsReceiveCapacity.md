---
id: SysvMessageExceedsReceiveCapacity
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# SysvMessageExceedsReceiveCapacity

## Summary

Identify msg_receive whose positive maxsize is smaller than byte length of proven same-queue same-type successfully sent nonserialized constant string, without MSG_NOERROR. Serialized or competing messages exclude.

## Detection

- D1. Report msg_receive whose positive maxsize is smaller than byte length of proven same-queue same-type successfully sent nonserialized constant string, without MSG_NOERROR. Serialized or competing messages exclude.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.
- D4. A variable read for the capacity, the receive flags, either message type, the sent payload or the serialize flag is proven only when its value at the call is known: the literal assigned to it, directly or through copies, advanced by any `++`, `--`, `+=` or `-=` with a known operand. Anything else that may have replaced the value before the call runs makes it unknown: another assignment on some path, a `foreach`, `catch`, destructuring, `global` or `static` binding, `extract()`, `eval` or an include, and a write through a reference to it (a closure capturing it by reference, an array item, a reference assignment or parameter) once code that can use that reference has run. In a loop around the call, such a write placed after the call counts too. A write that runs only after the call, and what another function or closure does to its own variable of the same name, do not matter. `$size = 9; $size++;` gives a capacity of 10, not 9.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E3. No report when D4 leaves a required value unknown.
- E2. Both `@custos-ignore SysvMessageExceedsReceiveCapacity` and `@noinspection SysvMessageExceedsReceiveCapacity` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Allow enough receive capacity for the message.`

## Fix

None. A repair requires a semantic decision or application error-handling policy.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced API exists. Do not apply extension contracts when the resolved API is unavailable. Gate syntax and version-specific behavior to the configured target.

## Examples

Finding:

```php
<?php
$queue = msg_get_queue(4312); if (msg_send($queue, 8, 'pineapple', false)) { <warning descr="Allow enough receive capacity for the message.">msg_receive($queue, 8, $type, 4, $message, false)</warning>; }
```

Valid case:

```php
<?php
$queue = msg_get_queue(4312); if (msg_send($queue, 8, 'pineapple', false)) { msg_receive($queue, 8, $type, 32, $message, false); }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
