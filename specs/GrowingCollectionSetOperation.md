---
id: GrowingCollectionSetOperation
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingCollectionSetOperation

## Summary

Report native set operations repeated over a collection retaining append growth. Regional work counts visited entries and relevant string conversions and comparisons; implementation-specific set-operation overhead remains unknown. A native fast path can bypass traversal, particularly when the second array is empty; work terms describe potential traversal rather than a mandatory full scan.

## Detection

Require a resolved global `array_diff` or `array_intersect` call with exactly two ordinary positional arguments. The first argument must be a growing native array, the second a distinct unchanged native array, and both arrays must contain only native integers or strings, including mixtures. Resolved forwarding helpers must preserve the distinct input bindings and unchanged second-array proof.

## Exceptions (no report)

- E1. Exclude callbacks, extra arguments, unknown element domains, aliases or references, mutable second input, fresh or reset first input, one-time processing, and result writeback into either input.
- E2. Exclude a provably empty second input for `array_diff`, whose native empty-input shortcut can bypass the growing input.

## Report

Report the consuming call:

> Avoid repeatedly comparing sets against a growing collection; maintain suitable state when valid.

## Fix

None. An application-specific rewrite must preserve zero-iteration behavior,
evaluation timing, errors, result values, and retained memory.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function differences(array $items)
{
    $values = [];
    $excluded = ['skip'];
    foreach ($items as $value) {
        if (is_int($value) || is_string($value)) {
            $values[] = $value;
            $result = <warning descr="Avoid repeatedly comparing sets against a growing collection; maintain suitable state when valid.">array_diff($values, $excluded)</warning>;
        }
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
