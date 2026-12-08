---
id: StringOffsetWriteTruncatesValue
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# StringOffsetWriteTruncatesValue

## Summary

Identify assignment of a proven string longer than one byte to an integer offset on a value proven to be a string; multibyte character strings still count bytes.

## Detection

- D1. Report assignment of a proven string longer than one byte to an integer offset on a value proven to be a string; multibyte character strings still count bytes.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore StringOffsetWriteTruncatesValue` and `@noinspection StringOffsetWriteTruncatesValue` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: error.
- Enabled by default: true.
- Message: `Assign one byte to a string offset.`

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
$s = 'dog'; <error descr="Assign one byte to a string offset.">$s[0] = 'AB'</error>;
```

Valid case:

```php
<?php
$s = 'dog'; $s[0] = 'A';
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
