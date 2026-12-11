---
id: QuadraticTrappedRainWater
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticTrappedRainWater

## Summary

Replace repeated left and right maximum scans with two moving boundaries.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(heights), initializes trapped water to zero, and visits each index. For each index, it initializes a left maximum to zero, scans indices zero through that index inclusively, and updates the maximum when a height is greater. It then initializes a right maximum to zero, scans from that index through the remaining input, and updates the right maximum similarly. It adds min(left maximum, right maximum) minus the current height to the water count. The callable returns the count.

Count and min must resolve to global builtins with ordinary positional arguments. All roles use distinct ordinary locals; the left and right scans may reuse the same inner-loop index. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Track water boundaries with two pointers: quadratic maximum scans can become O(n) time with O(1) auxiliary space.`

## Fix

Offer a risky two-pointer optimization on PHP 8.0 or later. Validate the entire input as a nonreference list of nonnegative native integers. For nonempty length n, require every height to be at most floor(PHP_INT_MAX / n), bounding the total water and all running arithmetic by PHP_INT_MAX. Empty inputs return zero without dividing by zero.

Move the lower boundary inward, maintaining the greatest height encountered from each side and adding its difference from the current bar. Return the accumulated water. Unsupported inputs execute the original body after every generated temporary has been cleared. Preserve original arithmetic, errors, object lifetimes, keys and input pointers. Earlier inspection requires risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

## Examples

```php
<?php

function trappedWater(array $heights)
{
    $size = count($heights);
    $water = 0;
    <warning descr="Track water boundaries with two pointers: quadratic maximum scans can become O(n) time with O(1) auxiliary space.">for ($i = 0; $i < $size; ++$i) {
        $left = 0;
        for ($j = 0; $j <= $i; ++$j) {
            if ($heights[$j] > $left) {
                $left = $heights[$j];
            }
        }
        $right = 0;
        for ($j = $i; $j < $size; ++$j) {
            if ($heights[$j] > $right) {
                $right = $heights[$j];
            }
        }
        $water += min($left, $right) - $heights[$i];
    }</warning>

    return $water;
}
```

```php
<?php

function trappedWater(array $heights)
{
    $__custosRainWater45_0Count = \count($heights);
    $__custosRainWater45_0Bound = $__custosRainWater45_0Count === 0 ? \PHP_INT_MAX : \intdiv(
        \PHP_INT_MAX,
        $__custosRainWater45_0Count
    );
    $__custosRainWater45_0Ordinal = 0;
    $__custosRainWater45_0Ok = true;
    foreach ($heights as $__custosRainWater45_0Key => $__custosRainWater45_0Value) {
        if (
            $__custosRainWater45_0Key !== $__custosRainWater45_0Ordinal
            || !\is_int($__custosRainWater45_0Value)
            || $__custosRainWater45_0Value < 0
            || $__custosRainWater45_0Value > $__custosRainWater45_0Bound
            || \ReflectionReference::fromArrayElement($heights, $__custosRainWater45_0Key) !== null
        ) {
            $__custosRainWater45_0Ok = false;
            break;
        }
        $__custosRainWater45_0Ordinal++;
    }
    unset($__custosRainWater45_0Key, $__custosRainWater45_0Value);
    if ($__custosRainWater45_0Ok) {
        $__custosRainWater45_0Left = 0;
        $__custosRainWater45_0Right = $__custosRainWater45_0Count - 1;
        $__custosRainWater45_0LeftMax = 0;
        $__custosRainWater45_0RightMax = 0;
        $water = 0;
        while ($__custosRainWater45_0Left <= $__custosRainWater45_0Right) {
            if ($heights[$__custosRainWater45_0Left] <= $heights[$__custosRainWater45_0Right]) {
                if ($heights[$__custosRainWater45_0Left] > $__custosRainWater45_0LeftMax) {
                    $__custosRainWater45_0LeftMax = $heights[$__custosRainWater45_0Left];
                }
                $water += $__custosRainWater45_0LeftMax - $heights[$__custosRainWater45_0Left];
                $__custosRainWater45_0Left++;
            } else {
                if ($heights[$__custosRainWater45_0Right] > $__custosRainWater45_0RightMax) {
                    $__custosRainWater45_0RightMax = $heights[$__custosRainWater45_0Right];
                }
                $water += $__custosRainWater45_0RightMax - $heights[$__custosRainWater45_0Right];
                $__custosRainWater45_0Right--;
            }
        }
        unset(
            $__custosRainWater45_0Count,
            $__custosRainWater45_0Bound,
            $__custosRainWater45_0Ordinal,
            $__custosRainWater45_0Key,
            $__custosRainWater45_0Value,
            $__custosRainWater45_0Ok,
            $__custosRainWater45_0Left,
            $__custosRainWater45_0Right,
            $__custosRainWater45_0LeftMax,
            $__custosRainWater45_0RightMax
        );

        return $water;
    }
    unset(
        $__custosRainWater45_0Count,
        $__custosRainWater45_0Bound,
        $__custosRainWater45_0Ordinal,
        $__custosRainWater45_0Key,
        $__custosRainWater45_0Value,
        $__custosRainWater45_0Ok,
        $__custosRainWater45_0Left,
        $__custosRainWater45_0Right,
        $__custosRainWater45_0LeftMax,
        $__custosRainWater45_0RightMax
    );

    $size = count($heights);
    $water = 0;
    for ($i = 0; $i < $size; ++$i) {
        $left = 0;
        for ($j = 0; $j <= $i; ++$j) {
            if ($heights[$j] > $left) {
                $left = $heights[$j];
            }
        }
        $right = 0;
        for ($j = $i; $j < $size; ++$j) {
            if ($heights[$j] > $right) {
                $right = $heights[$j];
            }
        }
        $water += min($left, $right) - $heights[$i];
    }

    return $water;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
