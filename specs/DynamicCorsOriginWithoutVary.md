---
id: DynamicCorsOriginWithoutVary
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# DynamicCorsOriginWithoutVary

## Summary

A cacheable response whose CORS origin varies by request needs Vary: Origin. Include the variation so shared caches distinguish those responses. This inspection is disabled by default because the intended policy or use can vary.

## Detection

- D1. Resolved header builds Access-Control-Allow-Origin from $_SERVER["HTTP_ORIGIN"] and same straight-line scope explicitly permits shared caching via Cache-Control public/max-age without Vary: Origin or Vary: *. Requires cacheability evidence; dynamic unrelated origins excluded.
- D1c. The supported initial proof uses an origin header followed by a contiguous block of known header operations. Private, no-store or no-cache directives do not establish shared cacheability. Unknown later operations discard final header-state proof; explicit replacement and removal must be accounted for.
- D1d. The header() statements directly before the origin header, with nothing else in between, belong to the same response. The nearest earlier Vary header naming Origin or `*` covers the origin, unless a later single-argument Vary header in the block replaces it. A Vary header passed a second argument may append rather than replace, so it neither removes existing coverage nor hides an older Vary header. An earlier header() call whose string is unknown discards the proof. Any other statement, or the start of the enclosing block, ends the backward scan; when a header() call before those statements, in the same function or top-level code, sends a Vary header or an unknown string, and no header_remove() call follows it, nothing is reported.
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

- Range: the violating expression or call, unless D1 specifies a narrower range.
- Severity: warning.
- Enabled by default: false.
- Message: Include Vary: Origin for cacheable origin-dependent responses.

## Fix

None. Choosing a repair requires intent or additional runtime information.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced builtin/extension is available. Respect syntax/version-specific receiver contracts; unavailable APIs are not this rule’s concern.

## Examples

```php
<?php
<warning descr="Include Vary: Origin for cacheable origin-dependent responses.">header("Access-Control-Allow-Origin: ".$_SERVER["HTTP_ORIGIN"])</warning>; header("Cache-Control: public, max-age=60");
```

Valid case:

```php
<?php
header("Access-Control-Allow-Origin: ".$_SERVER["HTTP_ORIGIN"]);header("Cache-Control: public, max-age=60");header("Vary: Origin");
```

Vary sent first:

```php
<?php
$origin = $_SERVER["HTTP_ORIGIN"];
header("Vary: Origin");
header("Access-Control-Allow-Origin: ".$origin);
header("Cache-Control: public, max-age=60");
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
