---
id: QuadraticSubarrayRangeSum
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticSubarrayRangeSum

## Summary

Sum subarray ranges using maximum and minimum ownership spans instead of visiting every interval.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(input), initializes the total to zero, and visits starting indices in an outer counted loop. Each iteration initializes a minimum to the global PHP_INT_MAX and a maximum to zero. An inner loop starts at that index and visits the remaining values. It conditionally updates the minimum when the current value is smaller, then the maximum when the value is greater, and adds maximum minus minimum to the total. The callable returns the total.

Count and the sentinel resolve to their global builtin and constant bindings. All roles use distinct ordinary locals.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Sum maximum and minimum ownership spans: quadratic range-sum scans can become O(n) time with O(n) auxiliary space.`

## Fix

None. A faster version can be written by hand with two monotonic-stack sweeps: one sums, for each value, the number of intervals where it is the maximum times that value, the other does the same for minima, and the result is the first sum minus the second. Each position is pushed and popped once, so this runs in O(n) time with O(n) extra memory, but it only matches the original for a plain list of integers whose products cannot overflow. Guarding those inputs automatically would add more code than the loops it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function rangeSum(array $values)
{
    $size = count($values);
    $total = 0;
    <warning descr="Sum maximum and minimum ownership spans: quadratic range-sum scans can become O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; ++$start) {
        $minimum = PHP_INT_MAX;
        $maximum = 0;
        for ($end = $start; $end < $size; ++$end) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total += $maximum - $minimum;
        }
    }</warning>

    return $total;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.

Either bound update, independently or together, may use an assignment of resolved global `min(current minimum, current value)` or `max(current maximum, current value)`, respectively. The minimum update must remain before the maximum update, with the stated argument order.
