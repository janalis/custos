---
id: UntrustedXmlWriterRawContent
group: Security
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# UntrustedXmlWriterRawContent

## Summary

Write untrusted XML content as escaped text.

## Detection

- D1. XMLWriter writeRaw receives directly or through unchanged local bindings an indexed _GET,_POST, _REQUEST or_COOKIE string. Exclude proven literal content, text(), and values reconstructed by a proven XML parser/serializer. Do not assume arbitrary sanitizers establish safety.
- D1e. The value must still be the one the client sent. Nothing is reported when, earlier in the same function or top-level code, one of these may have replaced or checked it:
  - a write to that superglobal or to `$GLOBALS`, including `unset`, a `foreach` target and taking a reference, or a `foreach` by reference over it;
  - a call or an object construction that is passed a request superglobal or `$GLOBALS`, whole or in part; only the builtins strlen, is_string, ctype_alnum, ctype_digit and in_array change nothing here;
  - a call of code that is not builtin, or an object construction, whose result is not used (`cleanRequest();`): it may clean the request for the whole script;
  - call_user_func, call_user_func_array, extract, parse_str or mb_parse_str, an included file, or eval.

  Any other earlier call, such as opening a connection, leaves the proof intact. Code too long to examine (4096 syntax nodes, nested functions excluded) is not reported.
- D2. Resolve builtin functions, extension classes, constants and method receivers, including aliases and supported named arguments. Inspect reachable operations in one lexical scope with bounded local flow.
- D3. Emit one finding per violating operation. Never infer policy from names or comments. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Exclude shadowed or unresolved symbols, incomplete code, unknown required constants, ambiguous receiver identity and unsupported versions. Reassignment, escaping aliases, and unknown calls invalidate dependent flow facts.
- E2. Both @custos-ignore UntrustedXmlWriterRawContent and @noinspection UntrustedXmlWriterRawContent suppress this native rule.

## Report

- Range: the complete violating expression or call identified by D1; source-to-use findings highlight the final unsafe use, except where D1 specifies the producer.
- Severity: warning.
- Enabled by default: true.
- Message: `Write untrusted XML content as escaped text.`

## Fix

None. A safe repair requires choosing values, error handling, or application behavior.

## Options

None.

## PHP versions

Apply on every supported PHP version only where the extension API and syntax exist.  Do not flag API unavailability through this rule.

## Examples

```php
<?php
function f(XMLWriter $w) { <warning descr="Write untrusted XML content as escaped text.">$w->writeRaw($_POST['caption'])</warning>; }
```

Valid case:

```php
<?php
function f(XMLWriter $w) { $w->text($_POST['caption']); }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
