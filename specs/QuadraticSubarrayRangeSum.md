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

Count and the sentinel resolve to their global builtin and constant bindings. All roles use distinct ordinary locals. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Sum maximum and minimum ownership spans: quadratic range-sum scans can become O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky pair of monotonic-stack sweeps on PHP 8.0 or later. Validate the entire input as a nonreference list of nonnegative native integers. Require length n below PHP_INT_MAX and check that the triangular interval count T = n times (n + 1) divided by two fits in an integer, halving an even factor and testing with division before multiplication. For nonempty inputs, require every value to be at most floor(PHP_INT_MAX / T). Empty inputs return zero without dividing by zero.

Compute the sum of interval maxima with previous strictly greater and next greater-or-equal boundaries, assigning ties to the rightmost maximum. Compute the sum of interval minima with previous strictly smaller and next smaller-or-equal boundaries, assigning ties to the rightmost minimum. Subtract the minimum total from the maximum total. The guards keep each ownership product, each total and their difference within integer bounds. Each sweep pushes and removes each position at most once.

Unsupported inputs execute the original body after all generated temporaries have been cleared. Preserve original arithmetic, errors, object lifetimes, keys and input pointers. Earlier inspection and extra storage require risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

```php
<?php

function rangeSum(array $values)
{
    $__custosRangeSum40_0Count = \count($values);
    $__custosRangeSum40_0Ok = $__custosRangeSum40_0Count < \PHP_INT_MAX;
    $__custosRangeSum40_0Triangles = 0;
    if ($__custosRangeSum40_0Ok) {
        $__custosRangeSum40_0A = $__custosRangeSum40_0Count;
        $__custosRangeSum40_0B = $__custosRangeSum40_0Count + 1;
        if ($__custosRangeSum40_0A % 2 === 0) {
            $__custosRangeSum40_0A = \intdiv($__custosRangeSum40_0A, 2);
        } else {
            $__custosRangeSum40_0B = \intdiv($__custosRangeSum40_0B, 2);
        }
        if ($__custosRangeSum40_0A > \intdiv(\PHP_INT_MAX, $__custosRangeSum40_0B)) {
            $__custosRangeSum40_0Ok = false;
        } else {
            $__custosRangeSum40_0Triangles = $__custosRangeSum40_0A * $__custosRangeSum40_0B;
        }
    }
    $__custosRangeSum40_0Bound = $__custosRangeSum40_0Triangles === 0 ? \PHP_INT_MAX : \intdiv(
        \PHP_INT_MAX,
        $__custosRangeSum40_0Triangles
    );
    $__custosRangeSum40_0Ordinal = 0;
    if ($__custosRangeSum40_0Ok) {
        foreach ($values as $__custosRangeSum40_0Key => $__custosRangeSum40_0Value) {
            if (
                $__custosRangeSum40_0Key !== $__custosRangeSum40_0Ordinal
                || !\is_int($__custosRangeSum40_0Value)
                || $__custosRangeSum40_0Value < 0
                || $__custosRangeSum40_0Value > $__custosRangeSum40_0Bound
                || \ReflectionReference::fromArrayElement($values, $__custosRangeSum40_0Key) !== null
            ) {
                $__custosRangeSum40_0Ok = false;
                break;
            }
            $__custosRangeSum40_0Ordinal++;
        }
        unset($__custosRangeSum40_0Key, $__custosRangeSum40_0Value);
    }
    if ($__custosRangeSum40_0Ok) {
        $__custosRangeSum40_0Stack = array();
        $__custosRangeSum40_0Top = 0;
        $__custosRangeSum40_0MaxTotal = 0;
        for ($__custosRangeSum40_0Position = 0; $__custosRangeSum40_0Position < $__custosRangeSum40_0Count; $__custosRangeSum40_0Position++) {
            while (
                $__custosRangeSum40_0Top > 0
                && $values[$__custosRangeSum40_0Stack[$__custosRangeSum40_0Top - 1]] <= $values[$__custosRangeSum40_0Position]
            ) {
                $__custosRangeSum40_0Top--;
                $__custosRangeSum40_0At = $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top];
                $__custosRangeSum40_0Previous = $__custosRangeSum40_0Top === 0 ? -1 : $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top - 1];
                $__custosRangeSum40_0Left = $__custosRangeSum40_0At - $__custosRangeSum40_0Previous;
                $__custosRangeSum40_0Right = $__custosRangeSum40_0Position - $__custosRangeSum40_0At;
                $__custosRangeSum40_0MaxTotal += $values[$__custosRangeSum40_0At] * $__custosRangeSum40_0Left * $__custosRangeSum40_0Right;
                unset($__custosRangeSum40_0Stack[$__custosRangeSum40_0Top]);
            }
            $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top] = $__custosRangeSum40_0Position;
            $__custosRangeSum40_0Top++;
        }
        while ($__custosRangeSum40_0Top > 0) {
            $__custosRangeSum40_0Top--;
            $__custosRangeSum40_0At = $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top];
            $__custosRangeSum40_0Previous = $__custosRangeSum40_0Top === 0 ? -1 : $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top - 1];
            $__custosRangeSum40_0Left = $__custosRangeSum40_0At - $__custosRangeSum40_0Previous;
            $__custosRangeSum40_0Right = $__custosRangeSum40_0Count - $__custosRangeSum40_0At;
            $__custosRangeSum40_0MaxTotal += $values[$__custosRangeSum40_0At] * $__custosRangeSum40_0Left * $__custosRangeSum40_0Right;
            unset($__custosRangeSum40_0Stack[$__custosRangeSum40_0Top]);
        }
        $__custosRangeSum40_0Stack = array();
        $__custosRangeSum40_0Top = 0;
        $__custosRangeSum40_0MinTotal = 0;
        for ($__custosRangeSum40_0Position = 0; $__custosRangeSum40_0Position < $__custosRangeSum40_0Count; $__custosRangeSum40_0Position++) {
            while (
                $__custosRangeSum40_0Top > 0
                && $values[$__custosRangeSum40_0Stack[$__custosRangeSum40_0Top - 1]] >= $values[$__custosRangeSum40_0Position]
            ) {
                $__custosRangeSum40_0Top--;
                $__custosRangeSum40_0At = $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top];
                $__custosRangeSum40_0Previous = $__custosRangeSum40_0Top === 0 ? -1 : $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top - 1];
                $__custosRangeSum40_0Left = $__custosRangeSum40_0At - $__custosRangeSum40_0Previous;
                $__custosRangeSum40_0Right = $__custosRangeSum40_0Position - $__custosRangeSum40_0At;
                $__custosRangeSum40_0MinTotal += $values[$__custosRangeSum40_0At] * $__custosRangeSum40_0Left * $__custosRangeSum40_0Right;
                unset($__custosRangeSum40_0Stack[$__custosRangeSum40_0Top]);
            }
            $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top] = $__custosRangeSum40_0Position;
            $__custosRangeSum40_0Top++;
        }
        while ($__custosRangeSum40_0Top > 0) {
            $__custosRangeSum40_0Top--;
            $__custosRangeSum40_0At = $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top];
            $__custosRangeSum40_0Previous = $__custosRangeSum40_0Top === 0 ? -1 : $__custosRangeSum40_0Stack[$__custosRangeSum40_0Top - 1];
            $__custosRangeSum40_0Left = $__custosRangeSum40_0At - $__custosRangeSum40_0Previous;
            $__custosRangeSum40_0Right = $__custosRangeSum40_0Count - $__custosRangeSum40_0At;
            $__custosRangeSum40_0MinTotal += $values[$__custosRangeSum40_0At] * $__custosRangeSum40_0Left * $__custosRangeSum40_0Right;
            unset($__custosRangeSum40_0Stack[$__custosRangeSum40_0Top]);
        }
        $total = $__custosRangeSum40_0MaxTotal - $__custosRangeSum40_0MinTotal;
        unset(
            $__custosRangeSum40_0Count,
            $__custosRangeSum40_0A,
            $__custosRangeSum40_0B,
            $__custosRangeSum40_0Triangles,
            $__custosRangeSum40_0Bound,
            $__custosRangeSum40_0Ordinal,
            $__custosRangeSum40_0Key,
            $__custosRangeSum40_0Value,
            $__custosRangeSum40_0Ok,
            $__custosRangeSum40_0Stack,
            $__custosRangeSum40_0Top,
            $__custosRangeSum40_0Position,
            $__custosRangeSum40_0At,
            $__custosRangeSum40_0Previous,
            $__custosRangeSum40_0Left,
            $__custosRangeSum40_0Right,
            $__custosRangeSum40_0MaxTotal,
            $__custosRangeSum40_0MinTotal
        );

        return $total;
    }
    unset(
        $__custosRangeSum40_0Count,
        $__custosRangeSum40_0A,
        $__custosRangeSum40_0B,
        $__custosRangeSum40_0Triangles,
        $__custosRangeSum40_0Bound,
        $__custosRangeSum40_0Ordinal,
        $__custosRangeSum40_0Key,
        $__custosRangeSum40_0Value,
        $__custosRangeSum40_0Ok,
        $__custosRangeSum40_0Stack,
        $__custosRangeSum40_0Top,
        $__custosRangeSum40_0Position,
        $__custosRangeSum40_0At,
        $__custosRangeSum40_0Previous,
        $__custosRangeSum40_0Left,
        $__custosRangeSum40_0Right,
        $__custosRangeSum40_0MaxTotal,
        $__custosRangeSum40_0MinTotal
    );

    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; ++$start) {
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
    }

    return $total;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.

Either bound update, independently or together, may use an assignment of resolved global `min(current minimum, current value)` or `max(current maximum, current value)`, respectively. The minimum update must remain before the maximum update, with the stated argument order.
