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

Count and the sentinel must resolve to their global builtin and constant bindings. All roles use distinct ordinary locals. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

The running minimum may instead be assigned from resolved global `min(current minimum, current value)` in that exact argument order. Require exactly two ordinary positional arguments, no unpacking or reference arguments, the same target local and the same indexed input access. Preserve the existing whole-body and role requirements.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Assign minimum ownership spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky stack optimization on PHP 8.0 or later. Validate the full input as a nonreference list of nonnegative native integers. Require length n below PHP_INT_MAX and check that the triangular interval count T = n times (n + 1) divided by two fits in an integer, halving an even factor and testing with division before multiplication. For nonempty inputs, require every value to be at most floor(PHP_INT_MAX / T). Empty inputs return zero without dividing by zero.

Maintain increasing stack positions. A new value resolves every preceding position with a greater or equal value, assigning ties to the rightmost minimum. Its previous strictly smaller boundary and next smaller-or-equal boundary determine its left and right ownership distances. Add value times those distances to the total, and resolve the final stack against the input length. The guards bound each product and the accumulated total by PHP_INT_MAX. Each position is pushed and removed at most once.

Unsupported inputs execute the original body after all generated temporaries have been cleared, preserving arithmetic, errors, object lifetimes, keys and input pointers. Earlier inspection and extra storage require risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

```php
<?php

function minimumSum(array $values)
{
    $__custosMinimumSum42_0Count = \count($values);
    $__custosMinimumSum42_0Ok = $__custosMinimumSum42_0Count < \PHP_INT_MAX;
    $__custosMinimumSum42_0Triangles = 0;
    if ($__custosMinimumSum42_0Ok) {
        $__custosMinimumSum42_0A = $__custosMinimumSum42_0Count;
        $__custosMinimumSum42_0B = $__custosMinimumSum42_0Count + 1;
        if ($__custosMinimumSum42_0A % 2 === 0) {
            $__custosMinimumSum42_0A = \intdiv($__custosMinimumSum42_0A, 2);
        } else {
            $__custosMinimumSum42_0B = \intdiv($__custosMinimumSum42_0B, 2);
        }
        if ($__custosMinimumSum42_0A > \intdiv(\PHP_INT_MAX, $__custosMinimumSum42_0B)) {
            $__custosMinimumSum42_0Ok = false;
        } else {
            $__custosMinimumSum42_0Triangles = $__custosMinimumSum42_0A * $__custosMinimumSum42_0B;
        }
    }
    $__custosMinimumSum42_0Bound = $__custosMinimumSum42_0Triangles === 0 ? \PHP_INT_MAX : \intdiv(
        \PHP_INT_MAX,
        $__custosMinimumSum42_0Triangles
    );
    $__custosMinimumSum42_0Ordinal = 0;
    if ($__custosMinimumSum42_0Ok) {
        foreach ($values as $__custosMinimumSum42_0Key => $__custosMinimumSum42_0Value) {
            if (
                $__custosMinimumSum42_0Key !== $__custosMinimumSum42_0Ordinal
                || !\is_int($__custosMinimumSum42_0Value)
                || $__custosMinimumSum42_0Value < 0
                || $__custosMinimumSum42_0Value > $__custosMinimumSum42_0Bound
                || \ReflectionReference::fromArrayElement($values, $__custosMinimumSum42_0Key) !== null
            ) {
                $__custosMinimumSum42_0Ok = false;
                break;
            }
            $__custosMinimumSum42_0Ordinal++;
        }
        unset($__custosMinimumSum42_0Key, $__custosMinimumSum42_0Value);
    }
    if ($__custosMinimumSum42_0Ok) {
        $__custosMinimumSum42_0Stack = array();
        $__custosMinimumSum42_0Top = 0;
        $total = 0;
        for ($__custosMinimumSum42_0Position = 0; $__custosMinimumSum42_0Position < $__custosMinimumSum42_0Count; $__custosMinimumSum42_0Position++) {
            while (
                $__custosMinimumSum42_0Top > 0
                && $values[$__custosMinimumSum42_0Stack[$__custosMinimumSum42_0Top - 1]] >= $values[$__custosMinimumSum42_0Position]
            ) {
                $__custosMinimumSum42_0Top--;
                $__custosMinimumSum42_0At = $__custosMinimumSum42_0Stack[$__custosMinimumSum42_0Top];
                $__custosMinimumSum42_0Previous = $__custosMinimumSum42_0Top === 0 ? -1 : $__custosMinimumSum42_0Stack[$__custosMinimumSum42_0Top - 1];
                $__custosMinimumSum42_0Left = $__custosMinimumSum42_0At - $__custosMinimumSum42_0Previous;
                $__custosMinimumSum42_0Right = $__custosMinimumSum42_0Position - $__custosMinimumSum42_0At;
                $total += $values[$__custosMinimumSum42_0At] * $__custosMinimumSum42_0Left * $__custosMinimumSum42_0Right;
                unset($__custosMinimumSum42_0Stack[$__custosMinimumSum42_0Top]);
            }
            $__custosMinimumSum42_0Stack[$__custosMinimumSum42_0Top] = $__custosMinimumSum42_0Position;
            $__custosMinimumSum42_0Top++;
        }
        while ($__custosMinimumSum42_0Top > 0) {
            $__custosMinimumSum42_0Top--;
            $__custosMinimumSum42_0At = $__custosMinimumSum42_0Stack[$__custosMinimumSum42_0Top];
            $__custosMinimumSum42_0Previous = $__custosMinimumSum42_0Top === 0 ? -1 : $__custosMinimumSum42_0Stack[$__custosMinimumSum42_0Top - 1];
            $__custosMinimumSum42_0Left = $__custosMinimumSum42_0At - $__custosMinimumSum42_0Previous;
            $__custosMinimumSum42_0Right = $__custosMinimumSum42_0Count - $__custosMinimumSum42_0At;
            $total += $values[$__custosMinimumSum42_0At] * $__custosMinimumSum42_0Left * $__custosMinimumSum42_0Right;
            unset($__custosMinimumSum42_0Stack[$__custosMinimumSum42_0Top]);
        }
        unset(
            $__custosMinimumSum42_0Count,
            $__custosMinimumSum42_0A,
            $__custosMinimumSum42_0B,
            $__custosMinimumSum42_0Triangles,
            $__custosMinimumSum42_0Bound,
            $__custosMinimumSum42_0Ordinal,
            $__custosMinimumSum42_0Key,
            $__custosMinimumSum42_0Value,
            $__custosMinimumSum42_0Ok,
            $__custosMinimumSum42_0Stack,
            $__custosMinimumSum42_0Top,
            $__custosMinimumSum42_0Position,
            $__custosMinimumSum42_0At,
            $__custosMinimumSum42_0Previous,
            $__custosMinimumSum42_0Left,
            $__custosMinimumSum42_0Right
        );

        return $total;
    }
    unset(
        $__custosMinimumSum42_0Count,
        $__custosMinimumSum42_0A,
        $__custosMinimumSum42_0B,
        $__custosMinimumSum42_0Triangles,
        $__custosMinimumSum42_0Bound,
        $__custosMinimumSum42_0Ordinal,
        $__custosMinimumSum42_0Key,
        $__custosMinimumSum42_0Value,
        $__custosMinimumSum42_0Ok,
        $__custosMinimumSum42_0Stack,
        $__custosMinimumSum42_0Top,
        $__custosMinimumSum42_0Position,
        $__custosMinimumSum42_0At,
        $__custosMinimumSum42_0Previous,
        $__custosMinimumSum42_0Left,
        $__custosMinimumSum42_0Right
    );

    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; ++$start) {
        $minimum = PHP_INT_MAX;
        for ($end = $start; $end < $size; ++$end) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            $total += $minimum;
        }
    }

    return $total;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
