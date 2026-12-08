---
id: XmlWriterMemoryOutputInUriMode
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# XmlWriterMemoryOutputInUriMode

## Summary

Identify outputMemory on a locally created XMLWriter whose latest successful open operation is openUri. Failed open or unknown state exclude.

## Detection

- D1. Report outputMemory on a locally created XMLWriter whose latest successful open operation is openUri. Failed open or unknown state exclude.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore XmlWriterMemoryOutputInUriMode` and `@noinspection XmlWriterMemoryOutputInUriMode` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Use URI output for a URI-backed XML writer.`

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
$w = new XMLWriter(); if ($w->openUri($path)) { $w->writeElement('item', 'q'); echo <warning descr="Use URI output for a URI-backed XML writer.">$w->outputMemory()</warning>; }
```

Valid case:

```php
<?php
$w = new XMLWriter(); if ($w->openMemory()) { $w->writeElement('item', 'q'); echo $w->outputMemory(); }
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
