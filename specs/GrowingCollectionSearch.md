---
id: GrowingCollectionSearch
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingCollectionSearch

## Summary

Report strict native searches repeated over a collection retaining loop-carried
append growth. The modeled work counts entries examined and relevant string
comparison bytes. Early matches can reduce work; no universal whole-function
quadratic bound or constant-time replacement is assumed.

## Detection

Require a proven native array whose retained elements are native integers or
strings, retained append growth across a repeating loop, and a resolved global
`in_array` or `array_search` call. The call has exactly three ordinary positional
arguments: a proven native integer or string needle, the growing collection,
and literal `true` enabling strict comparison.

Mixed collections containing only known native integers and strings qualify.
The needle may change between iterations, provided each current value has a
native integer or string proof. Ordinary by-value aliases, constant array-key
paths, and uniquely resolved forwarding helpers may retain the connection.

## Exceptions (no report)

- E1. Exclude loose comparison, omitted or nonliteral strictness, named or unpacked arguments, arrays or objects as needles, floating-point, boolean or null needles, unproven collection elements, fresh or reset state, fixed-key replacement, one-time processing, reference uncertainty, ambiguous dispatch, and incomplete analysis.
- E2. Do not emit conditional informational findings.

## Report

Report the search call:

> Avoid repeatedly searching a growing collection; maintain a suitable index when valid.

The region estimate counts examined entries and comparison bytes, with possible
early termination. It does not claim that every search traverses the entire
collection.

## Fix

None. A replacement must preserve strict type identity, returned keys, ordering,
and observable intermediate results.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function matchingPrefixes(array $items)
{
    $values = [];
    foreach ($items as $item) {
        if (is_int($item) || is_string($item)) {
            $values[] = $item;
            echo <warning descr="Avoid repeatedly searching a growing collection; maintain a suitable index when valid.">in_array('wanted', $values, true)</warning>;
        }
    }
}
```

```php
function independentSearches(array $items)
{
    foreach ($items as $item) {
        if (is_string($item)) {
            $values = [$item];
            echo in_array('wanted', $values, true);
        }
    }
}
```

The second example creates fresh state for each search.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
