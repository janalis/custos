---
id: LoopInvariantCollectionFilter
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# LoopInvariantCollectionFilter

## Summary

Report direct default native filtering repeated over an unchanged collection of native integers or strings. Reusing the result may avoid repeated entry processing and output construction.

## Detection

Require a resolved global `array_filter` call with exactly one ordinary positional native array argument. All elements must be native integers or strings, including mixtures. Prove that the collection contents, keys, and order remain unchanged across a repeating loop. Recognize direct native calls only.

## Exceptions (no report)

- E1. Exclude callbacks, flags, unknown element types, mutations, references, unknown effects, helper forwarding, unsupported arguments, one-time or unreachable processing, and incomplete proof.

## Report

Report the consuming call:

> Avoid repeatedly filtering an unchanged collection; reuse the filtered result when valid.

Region work counts examined entries or string bytes and produced output where
applicable. Native fast paths may reduce work; no universal whole-function
quadratic bound is claimed.

## Fix

None. An application-specific rewrite must preserve zero-iteration behavior,
evaluation timing, errors, result values, and retained memory.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function filtered(array $items)
{
    $values = [0, 'alpha', 2];
    foreach ($items as $item) {
        $selected = <warning descr="Avoid repeatedly filtering an unchanged collection; reuse the filtered result when valid.">array_filter($values)</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
