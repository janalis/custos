---
id: CurlResponseBodyWithoutReturnTransfer
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# CurlResponseBodyWithoutReturnTransfer

## Summary

Detect curl_exec result used as a string or JSON document when a locally created handle is proven never configured with CURLOPT_RETURNTRANSFER true.

## Detection

- D1. Report curl_exec result used as a string or JSON document when a locally created handle is proven never configured with CURLOPT_RETURNTRANSFER true.
- D2. Resolve builtin calls and named arguments before checking the contract. Project-local callees are considered only when their bodies or immutable summaries establish the required facts. The default is enabled, with positive proof required.
- D3. For flow-dependent conditions, require a reachable source-to-use path with no intervening invalidation. Unknown calls, ambiguous aliases or recursion cannot establish definite facts. When the proof is inconclusive, nothing is reported.
- D4. An option counts the same whether `curl_setopt()` or `curl_setopt_array()` sets it. The option array must be a literal, written in the call or held unchanged by a variable, whose keys are builtin constants. Its entries take effect in their order when the call runs, wherever the array was written. Any other array may set any option, so nothing is proven after it.

## Exceptions (no report)

- E1. Unknown handle origins/options, enabled return transfer, custom write callbacks with separately consumed body, and success checks are excluded.
- E3. A handle shared with another variable scope is not proven unconfigured, because that scope can set options without passing the handle to a call visible in the inspected scope. This covers a handle variable, or a local alias of it, listed in a closure `use` clause, referenced inside an arrow function, or bound by a `global` statement. Closures, arrow functions and `global` statements that do not name the handle leave the proof intact, as does a closure that merely declares its own variable of the same name.
- E2. Unresolved targets, incomplete required facts, suppressed findings and PHP versions lacking the referenced API or language feature produce no report. User declarations shadowing builtin names are not builtin contracts.

## Report

- Range: the complete violating call or expression identified by D1; for a declaration-state violation, the offending property access or assignment. Highlight the final unsafe use for source-to-use findings.
- Severity: warning.
- Message: `Enable response-body return before decoding curl output.`

## Fix

None: enabling return transfer changes output behavior and failure handling remains necessary.

## Options

None.

## PHP versions

Apply only on PHP versions supporting the referenced APIs and syntax (within the supported PHP versions). Builtin behavior and argument contracts follow the configured PHP version. Extension-specific calls require resolved extension API symbols; do not treat same-named application functions as extension calls.

## Examples

```php
<?php
$ch = curl_init('https://example.invalid/'); $body = curl_exec($ch); <warning descr="Enable response-body return before decoding curl output.">json_decode($body, true)</warning>;
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
