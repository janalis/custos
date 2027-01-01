---
id: HostCookiePrefixContractViolation
group: Security
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# HostCookiePrefixContractViolation

## Summary

A __Host- cookie requires Secure, path /, and no Domain attribute. Set those attributes together so browsers accept the intended cookie.

## Detection

- D1. Resolved setcookie/setrawcookie name is literal beginning __Host- and proven options violate Secure=true, Path=/, or omit Domain. Missing path/secure uses their builtin defaults; dynamic options excluded. Options-array keys are matched without regard to ASCII case, as the builtin does (`Secure`, `PATH`); when an array spells one option several ways, the spelling that comes last in array order decides.
- D1a. The legacy positional or named form is proven when the third argument is absent or a known integer, or when a later argument (`path`, `domain`, `secure`, `httponly`) is present, since PHP refuses those next to an options array. The expiry may then be any expression, such as `time() + 3600`.
- D2. Resolve builtin functions, classes, constants and methods; user-defined lookalikes are excluded. Follow only bounded local proof in one lexical scope.
- D3. Emit one finding per violating operation, not per supporting evidence statement. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Do not report unresolved or shadowed builtin names, unknown values, or incomplete receiver/type provenance. Unknown calls, aliases escaping, and intervening writes invalidate local proof. Similar code outside the stated detection contract is not a finding.
- E2. Both standard suppression forms suppress this native ID.

## Report

- Range: the violating expression or call, unless D1 specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: Set Secure and Path=/ and omit Domain for __Host- cookies.

## Fix

None. Choosing a repair requires intent or additional runtime information.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced builtin/extension is available. Respect syntax/version-specific receiver contracts; unavailable APIs are not this rule’s concern.

## Examples

```php
<?php
<warning descr="Set Secure and Path=/ and omit Domain for __Host- cookies.">setcookie("__Host-auth",$token,["secure"=>true,"path"=>"/app"])</warning>;
```

Valid case:

```php
<?php
setcookie("__Host-auth",$token,["secure"=>true,"path"=>"/"]);
setcookie("__Host-auth",$token,["Secure"=>true,"Path"=>"/"]);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
