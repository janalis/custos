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

Count and min must resolve to global builtins with ordinary positional arguments. All roles use distinct ordinary locals; the left and right scans may reuse the same inner-loop index.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Track water boundaries with two pointers: quadratic maximum scans can become O(n) time with O(1) auxiliary space.`

## Fix

None.

For a zero-based list of nonnegative integers, two indices moving inward from both ends, each remembering the tallest bar seen on its side, compute the same total in one linear pass with constant extra space. The hand-written version should only take that path for plain integer lists without references whose heights are small enough that the running total cannot overflow, and keep the original loop for anything else. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
