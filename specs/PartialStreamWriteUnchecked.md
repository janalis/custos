---
id: PartialStreamWriteUnchecked
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# PartialStreamWriteUnchecked

## Summary

Detect fwrite whose result is ignored or checked only against false when the complete payload is then claimed sent via unconditional return true.

## Detection

- D1. Report fwrite whose result is ignored or checked only against false when the complete payload is then claimed sent via unconditional return true. The check against false is matched with either operand first (`false === fwrite(...)`).
- D2. Resolve builtin calls and named arguments before checking the contract. Project-local callees are considered only when their bodies or immutable summaries establish the required facts. The default is enabled, with positive proof required.
- D3. For flow-dependent conditions, require a reachable source-to-use path with no intervening invalidation. Unknown calls, ambiguous aliases, recursion or code too complex to analyze cannot establish definite facts.

## Exceptions (no report)

- E1. Loops advancing by returned byte count, complete count checks, and best-effort writes without success claims are excluded.
- E2. Unresolved targets, incomplete required facts, suppressed findings and PHP versions lacking the referenced API or language feature produce no report. User declarations shadowing builtin names are not builtin contracts.

## Report

- Range: the complete violating call or expression identified by D1; for a declaration-state violation, the offending property access or assignment. Highlight the final unsafe use for source-to-use findings.
- Severity: warning.
- Message: `Verify that every payload byte was written.`

## Fix

No automatic fix: retry policy, nonblocking readiness and zero-byte writes need caller decisions.

## Options

None.

## PHP versions

Apply only on PHP versions supporting the referenced APIs and syntax (within the supported PHP versions). Builtin behavior and argument contracts follow the configured PHP version. Extension-specific calls require resolved extension API symbols; do not treat same-named application functions as extension calls.

## Examples

```php
<?php
function bad($socket, $payload) { <warning descr="Verify that every payload byte was written.">fwrite($socket, $payload)</warning>; return true; }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
