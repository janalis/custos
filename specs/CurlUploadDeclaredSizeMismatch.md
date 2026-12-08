---
id: CurlUploadDeclaredSizeMismatch
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# CurlUploadDeclaredSizeMismatch

## Summary

Identify INFILESIZE set to a known nonnegative integer different from exact remaining bytes of the same handle assigned to INFILE, with UPLOAD true and a locally known data:// read source. Unknown size or cursor excludes.

## Detection

- D1. Report INFILESIZE set to a known nonnegative integer different from exact remaining bytes of the same handle assigned to INFILE, with UPLOAD true and a locally known data:// read source. Unknown size or cursor excludes.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values or escaped aliases invalidate proof. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore CurlUploadDeclaredSizeMismatch` and `@noinspection CurlUploadDeclaredSizeMismatch` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Match the declared upload size to remaining bytes.`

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
$h = fopen('data://text/plain,abcdef', 'r'); curl_setopt($ch, CURLOPT_UPLOAD, true); curl_setopt($ch, CURLOPT_INFILE, $h); <warning descr="Match the declared upload size to remaining bytes.">curl_setopt($ch, CURLOPT_INFILESIZE, 99)</warning>;
```

Valid case:

```php
<?php
$h = fopen('data://text/plain,abcdef', 'r'); curl_setopt($ch, CURLOPT_UPLOAD, true); curl_setopt($ch, CURLOPT_INFILE, $h); curl_setopt($ch, CURLOPT_INFILESIZE, 6);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
