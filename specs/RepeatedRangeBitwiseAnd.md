---
id: RepeatedRangeBitwiseAnd
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeBitwiseAnd

## Summary

Answer repeated slice bitwise-AND queries through an indexed sparse table. Repeated scanning can become O(n log n + q) time with O(n log n) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a mask to global PHP_INT_MAX, iterate the global array_slice(values, query[0], query[1]) result, apply mask &= value, append the mask, and finally return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters or captures, defaults, variadics, superglobals, and captured algorithm-role locals.

The range slice may be assigned to a distinct local immediately before or after the mask initializer. Only the adjacent inner traversal may consume that local; capture, aliasing, or other use is excluded.

## Exceptions (no report)

- E1. Exclude altered operators, operands, bounds, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range bitwise AND: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

None. For non-negative integer values and queries, a hand-written version can build a sparse table once, where level k stores the AND of every block of 2^k consecutive values, then answer each clamped, non-empty query by combining the two possibly overlapping blocks that cover it; empty ranges keep PHP_INT_MAX. That takes O(n log n + q) time with O(n log n) extra memory. It is left to the developer because a safe automatic rewrite, which must validate every value and query and keep the original loop for the rest, would add more code than it removes.

## Options

None.

## PHP versions

No version restriction.

## Examples

```php
<?php

function rangeMasks(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range bitwise AND: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space.">foreach ($queries as $query) {
        $mask = PHP_INT_MAX;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            $mask &= $value;
        }
        $out[] = $mask;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
