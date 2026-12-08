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

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Assign maximum ownership spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky stack optimization on PHP 8.0 or later. Validate the full input as a nonreference list of nonnegative native integers. Require length n below PHP_INT_MAX and check that the triangular interval count T = n times (n + 1) divided by two fits in an integer, halving an even factor and testing with division before multiplication. For nonempty inputs, require every value to be at most floor(PHP_INT_MAX / T). Empty inputs return zero without dividing by zero.

Maintain decreasing stack positions. A new value resolves preceding positions with smaller or equal values, assigning ties to the rightmost maximum. Previous strictly greater and next greater-or-equal boundaries determine each position's left and right ownership distances. Add value times those distances, then resolve the final stack against the input length. Guards keep every product and the accumulated total within integer bounds. Each position is pushed and removed at most once.

Unsupported inputs execute the original body after all generated temporaries have been cleared. Preserve original arithmetic, errors, object lifetimes, keys and input pointers. Earlier inspection and extra storage require risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

Native custos inspection; no EA counterpart or conformance requirement.

The maximum update may instead assign the resolved global `max` of the current maximum and current value, in that exact argument order.
