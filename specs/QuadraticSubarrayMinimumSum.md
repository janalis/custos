---
id: QuadraticSubarrayMinimumSum
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticSubarrayMinimumSum

## Summary

Sum subarray minima using each position's ownership span instead of visiting every interval.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(input), initializes the total to zero, and visits starting indices in an outer counted loop. Each outer iteration initializes a minimum to the global PHP_INT_MAX. An inner loop starts at that index and visits the remaining values. It updates the minimum when the current value is smaller and adds that minimum to the total on every iteration. The callable returns the total.

Count and the sentinel must resolve to their global builtin and constant bindings. All roles use distinct ordinary locals.

The running minimum may instead be assigned from resolved global `min(current minimum, current value)` in that exact argument order. Require exactly two ordinary positional arguments, no unpacking or reference arguments, the same target local and the same indexed input access. Preserve the existing whole-body and role requirements.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Assign minimum ownership spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.`

## Fix

None. For a list of non-negative integers, a hand-written version can give each value the intervals where it is the minimum, using a stack of positions with increasing values: the previous strictly smaller value and the next smaller-or-equal value bound its left and right distances, and the value times both distances is added to the total. Every position is pushed and popped once, for O(n) time with O(n) extra memory, provided the products and the total cannot overflow. It is left to the developer because a safe automatic rewrite, which must validate the input and keep the original loops for other values, would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function minimumSum(array $values)
{
    $size = count($values);
    $total = 0;
    <warning descr="Assign minimum ownership spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; ++$start) {
        $minimum = PHP_INT_MAX;
        for ($end = $start; $end < $size; ++$end) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            $total += $minimum;
        }
    }</warning>

    return $total;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
