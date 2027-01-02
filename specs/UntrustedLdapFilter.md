---
id: UntrustedLdapFilter
group: Security
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# UntrustedLdapFilter

## Summary

Request data inserted directly into an LDAP filter can alter its syntax. Escape values for the LDAP filter context.

## Detection

- D1. Resolved ldap_search/list/read filter contains a direct request-superglobal value by concatenation or interpolation, not wrapped in a resolved ldap_escape call that escapes for the filter context. Limit propagation to unmodified locals, concatenation and the parts of a double-quoted or heredoc string.
- D1a. A request value is an element of `$_GET`, `$_POST`, `$_REQUEST`, `$_COOKIE` or `$_SERVER` read with a statically known key: a quoted string, a literal, or the bare word or number of simple interpolation such as `"$_GET[user]"`.
- D1b. ldap_escape protects the filter when its flags argument is omitted or is the integer zero (every byte is escaped), or when the flags provably include LDAP_ESCAPE_FILTER. When the flags are a known constant, integer or bitwise-or tree without that bit (for example LDAP_ESCAPE_DN alone, which leaves `*`, `(` and `)` intact), the escaped argument is examined as if the call were absent. Positional and named arguments are both read.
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
- E2. `$_SERVER` entries produced by the SAPI or by server configuration carry no client-chosen text and are not request values: REQUEST_TIME, REQUEST_TIME_FLOAT, SERVER_ADDR, SERVER_PORT, REMOTE_ADDR (an IP address, which holds no filter syntax), REMOTE_PORT, SERVER_SOFTWARE, GATEWAY_INTERFACE, SERVER_PROTOCOL, DOCUMENT_ROOT, SCRIPT_FILENAME and argc. Every other known key stays a request value, because many non-`HTTP_` entries (SERVER_NAME, REQUEST_METHOD, CONTENT_TYPE, REMOTE_USER, argv) can be influenced by the client.
- E3. ldap_escape with flags that cannot be evaluated, any other call wrapping the value, and a superglobal read with a dynamic key are unproven and not reported.
- E4. A backtick command passes its interpolated parts to the shell, not to the filter; it is not reported here.
- E5. Both standard suppression forms suppress this native ID.

## Report

- Range: the violating expression or call, unless D1 specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: Escape request data for LDAP filter syntax.

## Fix

None. Choosing a repair requires intent or additional runtime information.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced builtin/extension is available. Respect syntax/version-specific receiver contracts; unavailable APIs are not this rule’s concern.

From PHP 8.6 a partial application (`exec($cmd, ...)`) counts as the call each use of the closure makes: the arguments it binds are checked, and an argument left to a `?` or a trailing `...` comes with each call, unknown.

## Examples

```php
<?php
ldap_search($ldap,$base,<warning descr="Escape request data for LDAP filter syntax.">"(uid=".$_GET["user"].")"</warning>);
```

Valid case:

```php
<?php
ldap_search($link,$base,"(uid=".ldap_escape($_GET["user"],"",LDAP_ESCAPE_FILTER).")");
```

Escaping for the wrong context and interpolation are reported; server-generated entries are not:

```php
<?php
function byLogin($ldap, $base) {
    return ldap_search($ldap, $base, <warning descr="Escape request data for LDAP filter syntax.">"(uid={$_POST['login']})"</warning>);
}
function byName($ldap, $base) {
    return ldap_list($ldap, $base, <warning descr="Escape request data for LDAP filter syntax.">"(cn=" . ldap_escape($_GET["name"], "", LDAP_ESCAPE_DN) . ")"</warning>);
}
function createdBefore($ldap, $base) {
    return ldap_read($ldap, $base, "(createTimestamp<=" . $_SERVER["REQUEST_TIME"] . ")");
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
