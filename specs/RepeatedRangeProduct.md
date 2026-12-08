---
id: RepeatedRangeProduct
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeProduct

## Summary

Answer repeated slice products with prefix products and zero counts. Repeated multiplication can become O(n + q) time with O(n) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list, iterates queries, appends the global array_product(array_slice(values, query[0], query[1])) result, and returns the list. Require positional arguments, distinct ordinary local roles and an unkeyed by-value loop without additional effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals.

The query body may contain exactly an assignment of the range slice to a distinct local followed immediately by appending the global `array_product` of that local. The slice local must have no other use or capture.

## Exceptions (no report)

Exclude altered calls, bounds or operands, keyed output, extra statements and user-defined builtins.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index range products: repeated slice multiplication can become O(n + q) time with O(n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Fully validate all value cells as nonreferenced nonnegative native integers. Require each query cell to be a nonreferenced exact array with keys 0 and 1 containing nonreferenced nonnegative native integer offset and length. Check prefix-table size before allocation.

Build cumulative zero counts and cumulative products omitting zeros. Before each multiplication require that the entire nonzero product remains within the native integer maximum, using division before multiplication. Empty slices yield integer one, slices containing zeros yield integer zero, and other slices use exact integer division of bounding prefix products. Clamp length against the remaining input before offset addition. Preserve query order, sequential output keys and input pointer state.

For negative, floating, reference, malformed or overflowing inputs, run the original body after temporary cleanup, preserving native coercions, warnings, errors, floating results and side effects. Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function rangeProducts(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range products: repeated slice multiplication can become O(n + q) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $out[] = array_product(array_slice($values, $query[0], $query[1]));
    }</warning>

    return $out;
}
```

## Divergences

Native rule; no upstream counterpart.
