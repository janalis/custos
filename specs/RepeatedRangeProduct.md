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

- E1. Exclude altered calls, bounds or operands, keyed output, extra statements and user-defined builtins.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index range products: repeated slice multiplication can become O(n + q) time with O(n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

None. For nonnegative integer values and two-element nonnegative integer queries held without references, and when the product of all nonzero values fits the integer range, build cumulative counts of zeros and cumulative products of the nonzero values once. Each query then answers one for an empty range, zero when its range contains a zero, and otherwise the exact quotient of the two bounding prefix products. This takes O(n + q) time and O(n) extra memory. The rewrite is left to the developer because a safe automatic version would have to validate both arrays, guard against overflow and keep the original loop as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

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

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
