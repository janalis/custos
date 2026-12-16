---
id: GrowingStringSplit
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingStringSplit

## Summary

Report native splitting repeated over a string retaining nonempty loop-carried growth. The regional work counts processed bytes and materialized entries; limits and chunk sizes affect the cost. No universal whole-function quadratic bound is claimed.

## Detection

Require native string input that retains proven nonempty append growth across repeating iterations. Recognize resolved global `explode` with a nonempty literal separator and no limit or a literal integer limit of at least two; recognize `str_split` with no chunk size or a positive literal integer chunk size. Require ordinary positional arguments and successful native string provenance. Resolved forwarding helpers may preserve these argument requirements.

## Exceptions (no report)

- E1. Exclude resets, bounded or one-time processing, unknown or reference-exposed input, empty or unproven growth, unsupported limits, dynamic separators, and assigning the result back into the growing source.

## Report

Report the consuming call:

> Avoid repeatedly splitting a growing string; defer full-string work when possible.

## Fix

None. An application-specific rewrite must preserve zero-iteration behavior,
evaluation timing, errors, result values, and retained memory.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

PHP 5.3 and later, subject to the native function’s availability.

## Examples

```php
function pieces(array $items)
{
    $text = '';
    foreach ($items as $piece) {
        if (is_string($piece) && '' !== $piece) {
            $text .= $piece;
            $parts = <warning descr="Avoid repeatedly splitting a growing string; defer full-string work when possible.">explode(',', $text)</warning>;
        }
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
