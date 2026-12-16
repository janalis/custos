---
id: RepeatedRangeBoundedCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeBoundedCount

## Summary

Index repeated bounded counts within array slices. Repeated work can become O((n + q) log(n + q)) time with O(n + q) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a counter to zero and traverse global `array_slice(values, query[0], query[1])`. Increment the counter only when the value is at least `query[2]` and at most `query[3]`, in that order. Append the counter after traversal and return the output list. Require positional arguments, distinct ordinary locals, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals.

## Exceptions (no report)

- E1. Exclude changed operands, comparisons, initializers, additional statements, keyed loops and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index bounded range counts: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.`

The bounds describe repeated work, without promising a universal speedup.

## Fix

None.

When values are plain integers and every query holds integer offset, length and bounds, the queries can be answered offline: sort the values once, turn each query into two threshold events (count at most the upper bound minus count below the lower bound), and keep positional counts in a Fenwick index while sweeping the thresholds in order. That costs O((n + q) log(n + q)) time and O(n + q) extra memory instead of slicing and scanning per query. Inputs with other value types, malformed queries or referenced cells still need the original loops. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function bounded(array $values, array $queries)
{
    $out = [];
    <warning descr="Index bounded range counts: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value >= $query[2] && $value <= $query[3]) {
                ++$count;
            }
        }
        $out[] = $count;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
