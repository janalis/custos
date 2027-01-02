---
id: UntrustedXmlExternalEntityExpansion
group: Security
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# UntrustedXmlExternalEntityExpansion

## Summary

Expanding external entities in request-controlled XML can expose external resources. Disable that capability for untrusted documents.

## Detection

- D1. Resolved DOMDocument::loadXML receives direct request-superglobal data and options definitely contain both LIBXML_NOENT and LIBXML_DTDLOAD, without a supported LIBXML_NO_XXE option. LIBXML_NONET alone does not suppress: it blocks network resources but permits other external resource access. Report explicit external entity access capability. The no-XXE bit suppresses only for PHP 8.4 or later; the same numeric bit on PHP 8.3 or earlier does not establish protection.
- D1a. Input must be a directly written array-field access on $_GET, $_POST, $_REQUEST or $_COOKIE. Stored local values and other superglobals are excluded.
- D1b. The value must still be the one the client sent. Nothing is reported when, earlier in the same function or top-level code, one of these may have replaced or checked it:
  - a write to that superglobal or to `$GLOBALS`, including `unset`, a `foreach` target and taking a reference, or a `foreach` by reference over it;
  - a call or an object construction that is passed a request superglobal or `$GLOBALS`, whole or in part; only the builtins strlen, is_string, ctype_alnum, ctype_digit and in_array change nothing here;
  - a call of code that is not builtin, or an object construction, whose result is not used (`cleanRequest();`): it may clean the request for the whole script;
  - call_user_func, call_user_func_array, extract, parse_str or mb_parse_str, an included file, or eval.

  Any other earlier call, such as opening a connection, leaves the proof intact. Code too long to examine (4096 syntax nodes, nested functions excluded) is not reported.
- D1c. An earlier libxml_disable_entity_loader or libxml_set_external_entity_loader call in the same function or top-level code may restrict external entities, so nothing is reported after it.
- D2. Resolve builtin functions, classes, constants and methods; user-defined lookalikes are excluded. Follow only bounded local proof in one lexical scope.
- D3. Emit one finding per violating operation, not per supporting evidence statement. When the proof is inconclusive, nothing is reported.

## Exceptions (no report)

- E1. Do not report unresolved or shadowed builtin names, unknown values, or incomplete receiver/type provenance. Unknown calls, aliases escaping, and intervening writes invalidate local proof. Similar code outside the stated detection contract is not a finding.
- E2. Both standard suppression forms suppress this native ID.

## Report

- Range: the violating expression or call, unless D1 specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: Disable external entity expansion for request-controlled XML.

## Fix

None. Choosing a repair requires intent or additional runtime information.

## Options

None.

## PHP versions

Available on every supported PHP version when DOM/libxml is available. Treat LIBXML_NO_XXE as protection only on PHP 8.4 or later; a numeric no-XXE bit on an earlier target does not suppress the finding. LIBXML_NONET alone does not establish protection against local external resources.

## Examples

```php
<?php
$d=new DOMDocument(); <warning descr="Disable external entity expansion for request-controlled XML.">$d->loadXML($_POST["xml"],LIBXML_NOENT|LIBXML_DTDLOAD)</warning>;
```

Valid case:

```php
<?php
$d=new DOMDocument(); $d->loadXML($_POST["xml"],LIBXML_NONET);
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
