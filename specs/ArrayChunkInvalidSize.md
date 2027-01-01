---
id: ArrayChunkInvalidSize
group: Probable bugs
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# ArrayChunkInvalidSize

## Summary

Detect array_chunk with a size proven an integer less than one.

## Detection

- D1. Report array_chunk with a size proven an integer less than one.
- D2. Resolve builtin calls and named arguments before checking the contract. Project-local callees are considered only when their bodies or immutable summaries establish the required facts. The default is enabled, with positive proof required.
- D3. For flow-dependent conditions, require a reachable source-to-use path with no intervening invalidation. Unknown calls, ambiguous aliases or recursion cannot establish definite facts. When the proof is inconclusive, nothing is reported.
- D4. A size read from a variable is proven only when its value at the call is known: the literal assigned to it, directly or through copies, advanced by any `++`, `--`, `+=` or `-=` with a known operand. Anything else that may have replaced the value before the call runs makes it unknown: another assignment on some path, a `foreach`, `catch`, destructuring, `global` or `static` binding, `extract()`, `eval` or an include, and a write through a reference to it (a closure capturing it by reference, an array item, a reference assignment or parameter) once code that can use that reference has run. In a loop around the call, such a write placed after the call counts too. A write that runs only after the call, and what another function or closure does to its own variable of the same name, do not matter.

## Exceptions (no report)

- E1. Unknown sizes and values proven positive are excluded.
- E2. Unresolved targets, incomplete required facts, suppressed findings and PHP versions lacking the referenced API or language feature produce no report. User declarations shadowing builtin names are not builtin contracts.
- E3. A size variable whose value is unknown (D4) is not reported: `$size = 0; foreach ($headers as $h) { $size++; } array_chunk($items, $size);`. One stepped to another invalid size is: `$size = 0; $size--;`.

## Report

- Range: the complete violating call or expression identified by D1; for a declaration-state violation, the offending property access or assignment. Highlight the final unsafe use for source-to-use findings.
- Severity: error.
- Message: `Supply a positive chunk size.`

## Fix

None: a replacement size cannot be inferred.

## Options

None.

## PHP versions

Apply only on PHP versions supporting the referenced APIs and syntax (within the supported PHP versions). Builtin behavior and argument contracts follow the configured PHP version. Extension-specific calls require resolved extension API symbols; do not treat same-named application functions as extension calls.

## Examples

```php
<?php
<error descr="Supply a positive chunk size.">array_chunk($items,0)</error>;
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
