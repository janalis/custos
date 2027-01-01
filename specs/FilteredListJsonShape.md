---
id: FilteredListJsonShape
group: Probable bugs
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# FilteredListJsonShape

## Summary

Detect builtin json_encode consuming array_filter on a literal sequential array when default filtering certainly removes an interior element and leaves a later numeric key.

## Detection

- D1. Report builtin json_encode consuming array_filter on a literal sequential array when default filtering certainly removes an interior element and leaves a later numeric key.
- D2. Resolve builtin calls and named arguments before checking the contract. Project-local callees are considered only when their bodies or immutable summaries establish the required facts. The default is disabled; enable only when the stated intent matches the application.
- D3. For flow-dependent conditions, require a reachable source-to-use path with no intervening invalidation. Unknown calls, ambiguous aliases, recursion or code too complex to analyze cannot establish definite facts.

## Exceptions (no report)

- An explicit JSON_FORCE_OBJECT flag establishes object output intent. Unknown flags cannot prove list output intent and suppress this check.

- E1. Do not report a preserved contiguous list, explicit reindexing, or a deliberately keyed source array.
- E2. A local variable the literal is reached through (the filtered array, a variable item or key) is evidence only when its value at the call is known: the literal assigned to it, directly or through copies, advanced by any `++`, `--`, `+=` or `-=` with a known operand. Anything else that may have replaced the value before the call runs makes it unknown: another assignment on some path, a `foreach`, `catch`, destructuring, `global` or `static` binding, `extract()`, `eval` or an include, and a write through a reference to it (a closure capturing it by reference, an array item, a reference assignment or parameter) once code that can use that reference has run. In a loop around the call, such a write placed after the call counts too. A write that runs only after the call, and what another function or closure does to its own variable of the same name, do not matter.
- E3. Unresolved targets, incomplete required facts, suppressed findings and PHP versions lacking the referenced API or language feature produce no report. User declarations shadowing builtin names are not builtin contracts.

## Report

- Range: the complete violating call or expression identified by D1; for a declaration-state violation, the offending property access or assignment. Highlight the final unsafe use for source-to-use findings.
- Severity: warning.
- Message: `Reindex the filtered array before encoding a JSON list.`

## Fix

Wrap the filtered result in array_values only when the configured opt-in establishes that JSON list output is intended. Preserve the argument bytes.

A fix is offered only when the concrete prerequisites above are proven. Edits use exact source byte ranges, preserve comments and argument evaluation order, and introduce syntax supported by the configured PHP version. Never invent error-handling policy.

## Options

None.

## PHP versions

Apply only on PHP versions supporting the referenced APIs and syntax (within the supported PHP versions). Builtin behavior and argument contracts follow the configured PHP version. Extension-specific calls require resolved extension API symbols; do not treat same-named application functions as extension calls.

## Examples

```php
<?php
<warning descr="Reindex the filtered array before encoding a JSON list.">json_encode(array_filter([1, 0, 2]))</warning>;
```

```php
<?php
json_encode(\array_values(array_filter([1, 0, 2])));
```

```php
<?php
function capturedRows() {
    $rows = [1, 0, 2];
    $load = function () use (&$rows) { $rows = [3, 4]; };
    $load();
    return json_encode(array_filter($rows)); // no report: $rows is no longer the literal
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
