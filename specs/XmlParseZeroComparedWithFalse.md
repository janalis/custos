---
id: XmlParseZeroComparedWithFalse
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# XmlParseZeroComparedWithFalse

## Summary

Identify strict comparison of xml_parse result to boolean false. The API returns integer zero on failure; loose false and strict zero comparisons exclude.

## Detection

- D1. Report strict comparison of xml_parse result to boolean false. The API returns integer zero on failure; loose false and strict zero comparisons exclude.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore XmlParseZeroComparedWithFalse` and `@noinspection XmlParseZeroComparedWithFalse` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Compare XML parsing failure with integer zero.`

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
if (<warning descr="Compare XML parsing failure with integer zero.">xml_parse($p, $chunk, true) === false</warning>) { reject(); }
```

Valid case:

```php
<?php
if (xml_parse($p, $chunk, true) === 0) { reject(); }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
