---
id: RepeatedRangeBitwiseOr
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeBitwiseOr

## Summary

Answer repeated slice bitwise-OR queries through an indexed sparse table. Repeated scanning can become O(n log n + q) time with O(n log n) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a mask to integer zero, iterate the global array_slice(values, query[0], query[1]) result, apply mask |= value, append the mask, and finally return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters or captures, defaults, variadics, superglobals, and captured algorithm-role locals.

The slice may instead be assigned to a distinct ordinary local immediately before its traversal. The mask initialization and slice assignment may appear in either adjacent order. The local has no other use and cannot be captured or share another algorithm role. The exact-body, ordinary-assignment and reference exclusions remain in force.

## Exceptions (no report)

- E1. Exclude altered operators, operands, bounds, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range bitwise OR: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

None. For nonnegative integer values and two-element nonnegative integer queries held without references, build a sparse table whose level k holds the OR of each block of 2^k consecutive values, then answer each nonempty query by OR-ing the two possibly overlapping blocks that cover the clamped range; empty or out-of-range queries yield zero. This takes O(n log n + q) time and O(n log n) extra memory. The rewrite is left to the developer because a safe automatic version would have to validate both arrays, guard the table size and keep the original loops as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function rangeMasks(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range bitwise OR: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space.">foreach ($queries as $query) {
        $mask = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            $mask |= $value;
        }
        $out[] = $mask;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
