---
id: LoopInvariantStringSearch
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# LoopInvariantStringSearch

## Summary

Report direct native string searches repeated with unchanged native string inputs in a loop. Reusing a result may avoid repeated scanning; early matches can reduce work.

## Detection

Require a resolved global `strpos`, `substr_count`, or `str_contains` call with exactly two ordinary positional native string arguments. Both haystack and needle must remain unchanged across a repeating loop, and the needle must be proven nonempty. Recognize direct native calls only; forwarding helpers are outside this rule’s scope. `str_contains` requires PHP 8.0 or later.

## Exceptions (no report)

- E1. Exclude empty or unproven needles, changing haystacks or needles, reference uncertainty, unknown mutation-capable operations, unsupported arguments, one-time or unreachable processing, and incomplete proof.

## Report

Report the consuming call:

> Avoid repeatedly searching unchanged strings; reuse the search result when valid.

## Fix

None. An application-specific rewrite must preserve zero-iteration behavior,
evaluation timing, errors, result values, and retained memory.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

PHP 5.3 and later, subject to the native function’s availability.

## Examples

```php
function matches(array $items)
{
    $text = 'alpha,beta';
    foreach ($items as $item) {
        $position = <warning descr="Avoid repeatedly searching unchanged strings; reuse the search result when valid.">strpos($text, 'beta')</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
