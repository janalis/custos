---
id: PasswordUsedDirectlyAsEncryptionKey
group: Security
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# PasswordUsedDirectlyAsEncryptionKey

## Summary

Encryption APIs do not derive a cryptographic key from a password. Apply an appropriate key derivation function before encrypting or decrypting. This inspection is disabled by default because the intended policy or use can vary.

## Detection

- D1. Resolved openssl_encrypt/decrypt key argument directly references request data from a configurable password key list, default [password, passphrase]. Require request-origin expression and explicit configured key; generic request fields are excluded. KDF output is not direct password data.
- D1e. The value must still be the one the client sent. Nothing is reported when, earlier in the same function or top-level code, one of these may have replaced or checked it:
  - a write to that superglobal or to `$GLOBALS`, including `unset`, a `foreach` target and taking a reference, or a `foreach` by reference over it;
  - a call or an object construction that is passed a request superglobal or `$GLOBALS`, whole or in part; only the builtins strlen, is_string, ctype_alnum, ctype_digit and in_array change nothing here;
  - a call of code that is not builtin, or an object construction, whose result is not used (`cleanRequest();`): it may clean the request for the whole script;
  - call_user_func, call_user_func_array, extract, parse_str or mb_parse_str, an included file, or eval.

  Any other earlier call, such as opening a connection, leaves the proof intact. Code too long to examine (4096 syntax nodes, nested functions excluded) is not reported.
- D2. Resolve builtin functions, classes, constants and methods; user-defined lookalikes are excluded. Follow only bounded local proof in one lexical scope.
- D3. Emit one finding per violating operation, not per supporting evidence statement. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Do not report unresolved or shadowed builtin names, unknown values, or incomplete receiver/type provenance. Unknown calls, aliases escaping, and intervening writes invalidate local proof. Similar code outside the stated detection contract is not a finding.
- E2. Both standard suppression forms suppress this native ID.

## Report

- Range: the password-derived key argument.
- Severity: warning.
- Enabled by default: false.
- Message: Derive an encryption key from the password.

## Fix

None. Choosing a repair requires intent or additional runtime information.

## Options

| Option | Type | Default | Effect |
| --- | --- | --- | --- |
| passwordKeys | list | `["password", "passphrase"]` | Request fields that hold passwords; only these are checked when used as an encryption key. |

## PHP versions

Available on every supported PHP version where the referenced builtin/extension is available. Respect syntax/version-specific receiver contracts; unavailable APIs are not this rule’s concern.

## Examples

```php
<?php
openssl_encrypt($data,"aes-256-gcm",<warning descr="Derive an encryption key from the password.">$_POST["password"]</warning>,OPENSSL_RAW_DATA,$iv,$tag);
```

Valid case:

```php
<?php
$key=hash_pbkdf2("sha256",$_POST["password"],$salt,100000,32,true);$c=openssl_encrypt($s,"aes-256-gcm",$key,OPENSSL_RAW_DATA,$iv,$tag);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
