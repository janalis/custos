---
id: FractionalModuloOperand
group: Probable bugs
kind: flow
needs: [names, types, flow]
php: { min: "", max: "" }
---

# FractionalModuloOperand

## Summary

Identify modulo when either operand is a proven finite fractional numeric value with a nonzero fractional part. Integral floats and unknown numeric strings are excluded.

## Detection

A case condition runs before its own statements, including a return or break.
At file level, a preceding unconditional exit makes later statements
unreachable just as it does inside a namespace block.

- D1. Report modulo when either operand is a proven finite fractional numeric value with a nonzero fractional part. Integral floats and unknown numeric strings are excluded.
- D2. Resolve builtin functions, classes, constants and methods, including imports and supported named arguments. Follow only bounded local facts within one lexical scope. Receiver and argument provenance must establish the specific API contract; variable names and comments never prove intent.
- D3. An endless literal-truth loop hides following statements only when no
  break or goto can leave it. A goto to a label outside the loop preserves
  reachability there; PHP string escape decoding determines literal truth.
  Report one finding per violating operation. A reachable path, unchanged value identity and applicable API behavior are required. Intervening mutation, unknown calls involving tracked values, escaped aliases or code too complex to analyze invalidate proof.

- D4. A variable operand loses its proven value when the enclosing local scope lets it change outside the tracked assignments: a closure captures any variable by reference, `extract()` or single-argument `parse_str()` writes the local symbol table. In file scope the variable is a global, so a call to a function that is not a resolved builtin, a method or static call, or an object construction also drops the proof. Such code placed entirely after the modulo is ignored unless the modulo sits inside a loop of the same scope. `goto` jumps are followed like loops: a write the operation can be reached from again, through a jump back, drops the proof, a write placed after it that no jump leads back from does not. A scope that contains both `goto` and `try` never yields a proven variable value.

## Exceptions (no report)

- E1. Exclude unresolved required symbols, user-defined lookalikes, incomplete syntax, unknown required values and unsupported versions. Cases outside D1 receive no finding.
- E2. Both `@custos-ignore FractionalModuloOperand` and `@noinspection FractionalModuloOperand` suppress this native rule.

## Report

- Range: the complete violating call or expression. Follow D1 if it specifies a narrower range.
- Severity: error.
- Enabled by default: true.
- Message: `Use fmod for fractional operands.`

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
$r = <error descr="Use fmod for fractional operands.">9 % 0.25</error>;
```

Valid case:

```php
<?php
$r = fmod(9, 0.25);
```

No finding, because the closure may have replaced the fractional value:

```php
<?php
function bucket(int $n): int {
    $width = 1.5;
    $widen = function () use (&$width) { $width = (int) ceil($width); };
    $widen();
    return $n % $width;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement. Conservative proof intentionally excludes unknown runtime state and intent.
