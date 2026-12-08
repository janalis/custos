---
id: XmlWriterAttributeAfterContent
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# XmlWriterAttributeAfterContent

## Summary

Identify writeAttribute or startAttribute on same resolved XMLWriter after text/writeElement in its current element, with no new startElement or endElement. Maintain bounded local element stack; unknown writer calls invalidate state.

## Detection

- D1. Report writeAttribute or startAttribute on same resolved XMLWriter after text/writeElement in its current element, with no new startElement or endElement. Maintain bounded local element stack; unknown writer calls invalidate state.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore XmlWriterAttributeAfterContent` and `@noinspection XmlWriterAttributeAfterContent` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: warning.
- Enabled by default: true.
- Message: `Write attributes before element content.`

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
$w = new XMLWriter(); $w->openMemory(); $w->startElement('item'); $w->text('body'); <warning descr="Write attributes before element content.">$w->writeAttribute('id', '7')</warning>;
```

Valid case:

```php
<?php
$w = new XMLWriter(); $w->openMemory(); $w->startElement('item'); $w->writeAttribute('id', '7'); $w->text('body');
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
