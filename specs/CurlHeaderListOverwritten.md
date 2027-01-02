---
id: CurlHeaderListOverwritten
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# CurlHeaderListOverwritten

## Summary

Setting cURL's HTTP header list again replaces the earlier list. Combine required headers before applying the final configuration. This inspection is disabled by default because the intended policy or use can vary.

## Detection

- D1. Same curl handle receives two CURLOPT_HTTPHEADER literal lists before execution, first containing Authorization and second lacking it. Neither list is empty/reset-intent and no intervening execution. Highlight second list.
- D2. Resolve builtin functions, classes, constants and methods; user-defined lookalikes are excluded. Follow only bounded local proof in one lexical scope.
- D3. Emit one finding per violating operation, not per supporting evidence statement. When the proof is inconclusive, nothing is reported.
- D4. An option counts the same whether `curl_setopt()` or `curl_setopt_array()` sets it. The option array must be a literal, written in the call or held unchanged by a variable, whose keys are builtin constants. Its entries take effect in their order when the call runs, wherever the array was written. Any other array may set any option, so nothing is proven after it.

## Exceptions (no report)

- E1. Do not report unresolved or shadowed builtin names, unknown values, or incomplete receiver/type provenance. Unknown calls, aliases escaping, and intervening writes invalidate local proof. Similar code outside the stated detection contract is not a finding.
- E1a. An opaque handle copied into another binding, an array, a property or a closure no longer has exclusive local ownership. Do not use local option history to prove its current configuration after that escape.
- E2. Both standard suppression forms suppress this native ID.

## Report

- Range: the violating expression or call, unless D1 specifies a narrower range.
- Severity: warning.
- Enabled by default: false.
- Message: Combine HTTP headers before setting the final list.

## Fix

None. Choosing a repair requires intent or additional runtime information.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced builtin/extension is available. Respect syntax/version-specific receiver contracts; unavailable APIs are not this rule’s concern.

## Examples

```php
<?php
$h=curl_init();curl_setopt($h,CURLOPT_HTTPHEADER,["Authorization: Bearer x"]);curl_setopt($h,CURLOPT_HTTPHEADER,<warning descr="Combine HTTP headers before setting the final list.">["Accept: application/json"]</warning>);curl_exec($h);
```

Valid case:

```php
<?php
$h=curl_init($url);curl_setopt($h,CURLOPT_HTTPHEADER,["Authorization: Bearer ".$token,"Accept: application/json"]);curl_exec($h);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
