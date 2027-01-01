---
id: GdPngCompressionOutsideSupportedRange
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# GdPngCompressionOutsideSupportedRange

## Summary

Identify imagepng quality argument known integer outside -1 through9; -1 is the supported default sentinel.

## Detection

- D1. Report imagepng quality argument known integer outside -1 through9; -1 is the supported default sentinel.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. A level read from a local variable is proven only when its value at the call is known: the literal assigned to it, directly or through copies, advanced by any `++`, `--`, `+=` or `-=` with a known operand. Anything else that may have replaced the value before the call runs makes it unknown: another assignment on some path, a `foreach`, `catch`, destructuring, `global` or `static` binding, `extract()`, `eval` or an include, and a write through a reference to it (a closure capturing it by reference, an array item, a reference assignment or parameter) once code that can use that reference has run. In a loop around the call, such a write placed after the call counts too. A write that runs only after the call, and what another function or closure does to its own variable of the same name, do not matter. A call that is not a resolved function may take the variable by reference; passing it by value to a resolved function keeps the proof.
- E3. Both `@custos-ignore GdPngCompressionOutsideSupportedRange` and `@noinspection GdPngCompressionOutsideSupportedRange` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: error.
- Enabled by default: true.
- Message: `Supply PNG compression between zero and nine.`

## Fix

None. A repair requires a semantic decision or application error-handling policy.

## Options

None.

## PHP versions

Available on every supported PHP version where the referenced API exists. Do not apply extension contracts when the resolved API is unavailable. Gate syntax and version-specific behavior to the configured target.

## Examples

Finding:

```php
<?php
<error descr="Supply PNG compression between zero and nine.">imagepng($image, $path, 90)</error>;
```

Valid case:

```php
<?php
imagepng($image, $path, 9);
```

Valid case (the level is 9 when the call runs):

```php
<?php
function save($image, $path) {
    $level = 10;
    $level--;
    imagepng($image, $path, $level);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
