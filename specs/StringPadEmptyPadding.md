---
id: StringPadEmptyPadding
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# StringPadEmptyPadding

## Summary

Identify str_pad with a proven empty pad string only when requested length exceeds known byte length of input.

## Detection

- D1. Report str_pad with a proven empty pad string only when requested length exceeds known byte length of input.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.
- D4. Each of the three arguments may be a literal or a local variable holding one proven literal. A variable argument counts only while that literal is still its value at the call (see E3).

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore StringPadEmptyPadding` and `@noinspection StringPadEmptyPadding` suppress this native rule.
- E3. No report when a variable argument may have changed since its literal was assigned: the variable is incremented or decremented, it is captured by reference by a closure, or `extract()` is called in the same scope. The change counts when it sits before the call in the source, or anywhere in a loop that also encloses the call. The same check applies to variables the argument was copied from, through at most eight plain copies; a longer chain gives no report. A change that can only happen after the call keeps the report.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: error.
- Enabled by default: true.
- Message: `Supply a nonempty padding string.`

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
<error descr="Supply a nonempty padding string.">str_pad('q', 8, '')</error>;
```

Valid case:

```php
<?php
str_pad('q', 1, '');
```

Valid case, the length is no longer the assigned literal:

```php
<?php
$width = 3;
$width--;
$width--;
str_pad('ab', $width, '');
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
