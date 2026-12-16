---
id: GrowingCollectionFilter
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingCollectionFilter

## Summary

Report default native filtering repeated over a collection retaining loop-carried append growth. The regional work counts visited entries and output entries, without assuming every input is retained.

## Detection

Require a proven native array whose retained elements are native integers or strings, including mixtures of those types. Recognize a resolved global `array_filter` call with exactly one ordinary positional argument. Growth must survive a repeating loop backedge. Resolved forwarding helpers may preserve the same native argument proof.

## Exceptions (no report)

- E1. Exclude callbacks, flags, named or unpacked arguments, unknown element domains, references or ambiguous mutation, fresh or reset collections, one-time processing, and result writeback into the growing source.

## Report

Report the consuming call:

> Avoid repeatedly filtering a growing collection; defer full-collection work when possible.

## Fix

None. An application-specific rewrite must preserve zero-iteration behavior,
evaluation timing, errors, result values, and retained memory.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

PHP 5.3 and later, subject to the native function’s availability.

## Examples

```php
function selected(array $items)
{
    $values = [];
    foreach ($items as $value) {
        if (is_int($value) || is_string($value)) {
            $values[] = $value;
            $filtered = <warning descr="Avoid repeatedly filtering a growing collection; defer full-collection work when possible.">array_filter($values)</warning>;
        }
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
