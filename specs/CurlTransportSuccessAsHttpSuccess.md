---
id: CurlTransportSuccessAsHttpSuccess
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# CurlTransportSuccessAsHttpSuccess

## Summary

Detect curl_exec success used as the sole condition for a literal successful return when no HTTP response-code validation occurs for that handle. The comparison with false is matched with either operand first, so `false !== curl_exec($ch)` counts too.

## Detection

- D1. Report curl_exec success used as the sole condition for a literal successful return when no HTTP response-code validation occurs for that handle.
- D2. Resolve builtin calls and named arguments before checking the contract. Project-local callees are considered only when their bodies or immutable summaries establish the required facts. The default is disabled; enable only when the stated intent matches the application.
- D3. For flow-dependent conditions, require a reachable source-to-use path with no intervening invalidation. Unknown calls, ambiguous aliases or recursion cannot establish definite facts. When the proof is inconclusive, nothing is reported.
- D4. An option counts the same whether `curl_setopt()` or `curl_setopt_array()` sets it. The option array must be a literal, written in the call or held unchanged by a variable, whose keys are builtin constants. Its entries take effect in their order when the call runs, wherever the array was written. Any other array may set any option, so nothing is proven after it.

## Exceptions (no report)

- E1. Non-HTTP protocols, configured fail-on-error, explicit permitted status checks, and escaped handles invalidate the report.
- E2. Unresolved targets, incomplete required facts, suppressed findings and PHP versions lacking the referenced API or language feature produce no report. User declarations shadowing builtin names are not builtin contracts.

## Report

- Range: the complete violating call or expression identified by D1; for a declaration-state violation, the offending property access or assignment. Highlight the final unsafe use for source-to-use findings.
- Severity: warning.
- Message: `Check the HTTP response status before reporting success.`

## Fix

None: accepted HTTP statuses are application-specific.

## Options

None.

## PHP versions

Apply only on PHP versions supporting the referenced APIs and syntax (within the supported PHP versions). Builtin behavior and argument contracts follow the configured PHP version. Extension-specific calls require resolved extension API symbols; do not treat same-named application functions as extension calls.

## Examples

```php
<?php
function bad($url) { $ch = curl_init('https://example.invalid/api'); if (<warning descr="Check the HTTP response status before reporting success.">curl_exec($ch)</warning> !== false) { return true; } return false; }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
