---
id: QuadraticSubarrayMaximumSum
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticSubarrayMaximumSum

## Summary

Sum subarray maxima using ownership spans instead of visiting every interval.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(input), initializes the total to zero, and visits starting indices in an outer counted loop. Each outer iteration initializes a maximum to zero. An inner loop starts at that index and visits the remaining values. It updates the maximum when the current value is greater and adds that maximum to the total on every iteration. The callable returns the total.

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Assign maximum ownership spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.`

## Fix

None.

For a zero-based list of nonnegative integers, a stack of positions with decreasing values gives, for each element, how far its ownership as the maximum extends to the left and to the right; adding each value times those two distances yields the same total in linear time with linear extra space. A hand-written version must take that path only for plain integer lists without references whose values are small enough that the products and the total cannot overflow, and keep the original loops otherwise. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function maximumSum(array $values)
{
    $size = count($values);
    $total = 0;
    <warning descr="Assign maximum ownership spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; ++$start) {
        $maximum = 0;
        for ($end = $start; $end < $size; ++$end) {
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total += $maximum;
        }
    }</warning>

    return $total;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.

The maximum update may instead assign the resolved global `max` of the current maximum and current value, in that exact argument order.
