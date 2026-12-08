---
id: CurlMultiSuccessAssumedPerTransfer
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# CurlMultiSuccessAssumedPerTransfer

## Summary

Successful multi-transfer execution does not establish that each request succeeded. Inspect the completion result for every added transfer.

## Detection

- D1. A curl_multi_exec result compared to CURLM_OK and completed running count guards unconditional true return, with no curl_multi_info_read inspection on that handle. Match complete function-local transfer lifecycle, not arbitrary success-named consumers. The comparison counts with either operand written first, so `CURLM_OK === curl_multi_exec(...)` is matched too.
- D1a. Require at least one resolved curl_multi_add_handle on the same locally initialized multi handle before execution. Empty multi handles are valid and excluded. The handle must be held in a plain local variable.
- D1b. Before the guarding `if`, every use of that variable must be either the target of a plain assignment or a direct argument of a resolved lifecycle builtin: curl_multi_add_handle, curl_multi_exec, curl_multi_select, curl_multi_setopt or curl_multi_errno. These drive the handle without exposing per-transfer results and without detaching transfers.
- D2. Resolve builtin functions, classes, constants and methods; user-defined lookalikes are excluded. Follow only bounded local proof in one lexical scope.
- D3. Emit one finding per violating operation, not per supporting evidence statement. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Do not report unresolved or shadowed builtin names, unknown values, or incomplete receiver/type provenance. Unknown calls, aliases escaping, and intervening writes invalidate local proof. Similar code outside the stated detection contract is not a finding.
- E1a. Any other use of the handle variable before the guarding `if` drops the report, because the code receiving the handle may inspect or change the transfers: passing it to a user function, method, static method, constructor, dynamic callee or any builtin outside the D1b list (including curl_multi_info_read, curl_multi_remove_handle and curl_multi_close), spreading it, copying it to another variable, binding it by reference, storing it in a property or array, capturing it in a closure or arrow function, or reaching it by name through a variable variable, `compact()` or `get_defined_vars()`.
- E2. Both standard suppression forms suppress this native ID.

## Report

- Range: the violating expression or call, unless D1 specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: Inspect each completed transfer result.

## Fix

None. Choosing a repair requires intent or additional runtime information.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced builtin/extension is available. Respect syntax/version-specific receiver contracts; unavailable APIs are not this rule’s concern.

## Examples

```php
<?php
function bad(){$h=curl_multi_init();curl_multi_add_handle($h,curl_init());if(<warning descr="Inspect each completed transfer result.">curl_multi_exec($h,$running)</warning>===CURLM_OK && !$running){return true;}}
```

Valid cases:

```php
<?php
function failures($m){$n=0;while($info=curl_multi_info_read($m)){if($info["result"]!==CURLE_OK){$n++;}}return $n;}
function viaHelper(){$h=curl_multi_init();curl_multi_add_handle($h,curl_init());if(failures($h)>0){return false;}if(curl_multi_exec($h,$running)===CURLM_OK && !$running){return true;}}
```

```php
<?php
function run($m){curl_multi_exec($m,$running);while($info=curl_multi_info_read($m)){if($info["result"]!==CURLE_OK){return false;}}return !$running;}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
