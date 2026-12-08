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

## Exceptions

Exclude changed operands, comparisons, initializers, additional statements, keyed loops and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index bounded range counts: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.`

The bounds describe repeated work, without promising a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Validate values as nonreferenced native integers. Each query must be a nonreferenced exact array with keys 0, 1, 2 and 3 containing nonreferenced native integers. Offset and length must be nonnegative. Bounds may be signed integers.

Sort values by value and process two threshold events per query: subtract the count strictly below the lower bound and add the count at most the upper bound. Maintain positional counts in a Fenwick index, and restore original query order. Empty clipped slices and reversed bounds return zero. Clamp length before adding offsets; never adjust either threshold by one. Check doubled query storage and index increment arithmetic before indexed processing. Preserve sequential output keys and input pointer state.

Unsupported values, references, bounds or sizes execute the full original body after temporary cleanup, retaining native coercions, warnings, errors and side effects. Exclude fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

The quick-fix requires PHP 8.0 or later.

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

Native rule; no upstream counterpart.
