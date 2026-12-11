---
id: QuadraticHistogramRectangle
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticHistogramRectangle

## Summary

Replace repeated histogram interval scans with a monotonic stack.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(heights), initializes the best area to zero, and visits starting indices in an outer counted loop. Each outer iteration initializes a minimum height to the global PHP_INT_MAX. An inner counted loop starts at that index and visits the remaining bars. It updates the minimum when the current height is smaller, computes minimum times (end minus start plus one), and updates the best area when that area is greater. The callable returns the best area.

Count must resolve to the global builtin with one ordinary positional argument, and the sentinel must resolve to the global constant. All roles use distinct ordinary locals. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

The running minimum update may instead assign resolved global `min(current minimum, current height)` in that exact argument order. The best-area update may independently assign resolved global `max(current best, current area)` in that exact order. Either or both assignments are supported. Require two ordinary positional arguments without unpacking or reference arguments and the same distinct local roles. The complete-body requirement remains unchanged.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Resolve histogram spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky stack optimization on PHP 8.0 or later. Validate the full input as a nonreference list of nonnegative native integers. For nonempty length n, require every height to be at most floor(PHP_INT_MAX / n), bounding every rectangle area by PHP_INT_MAX. Empty inputs return zero without dividing by zero.

Keep unresolved bar positions on an increasing stack. A lower bar resolves preceding taller bars using the distance to the remaining stack boundary. Resolve the final stack using the input length. Equal heights and zero bars preserve the greatest rectangle area. Each bar is pushed and removed at most once. Unsupported inputs execute the original body after every generated temporary has been cleared. Preserve original arithmetic, errors, object lifetimes, keys and input pointers. Earlier inspection and additional storage require risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

## Examples

```php
<?php

function histogramArea(array $heights)
{
    $size = count($heights);
    $best = 0;
    <warning descr="Resolve histogram spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; ++$i) {
        $minimum = PHP_INT_MAX;
        for ($j = $i; $j < $size; ++$j) {
            if ($heights[$j] < $minimum) {
                $minimum = $heights[$j];
            }
            $area = $minimum * ($j - $i + 1);
            if ($area > $best) {
                $best = $area;
            }
        }
    }</warning>

    return $best;
}
```

```php
<?php

function histogramArea(array $heights)
{
    $__custosHistogram46_0Count = \count($heights);
    $__custosHistogram46_0Bound = $__custosHistogram46_0Count === 0 ? \PHP_INT_MAX : \intdiv(
        \PHP_INT_MAX,
        $__custosHistogram46_0Count
    );
    $__custosHistogram46_0Ordinal = 0;
    $__custosHistogram46_0Ok = true;
    foreach ($heights as $__custosHistogram46_0Key => $__custosHistogram46_0Value) {
        if (
            $__custosHistogram46_0Key !== $__custosHistogram46_0Ordinal
            || !\is_int($__custosHistogram46_0Value)
            || $__custosHistogram46_0Value < 0
            || $__custosHistogram46_0Value > $__custosHistogram46_0Bound
            || \ReflectionReference::fromArrayElement($heights, $__custosHistogram46_0Key) !== null
        ) {
            $__custosHistogram46_0Ok = false;
            break;
        }
        $__custosHistogram46_0Ordinal++;
    }
    unset($__custosHistogram46_0Key, $__custosHistogram46_0Value);
    if ($__custosHistogram46_0Ok) {
        $__custosHistogram46_0Stack = array();
        $__custosHistogram46_0Top = 0;
        $best = 0;
        for ($__custosHistogram46_0Position = 0; $__custosHistogram46_0Position < $__custosHistogram46_0Count; $__custosHistogram46_0Position++) {
            while (
                $__custosHistogram46_0Top > 0
                && $heights[$__custosHistogram46_0Stack[$__custosHistogram46_0Top - 1]] > $heights[$__custosHistogram46_0Position]
            ) {
                $__custosHistogram46_0Top--;
                $__custosHistogram46_0At = $__custosHistogram46_0Stack[$__custosHistogram46_0Top];
                $__custosHistogram46_0Left = $__custosHistogram46_0Top === 0 ? 0 : $__custosHistogram46_0Stack[$__custosHistogram46_0Top - 1] + 1;
                $__custosHistogram46_0Width = $__custosHistogram46_0Position - $__custosHistogram46_0Left;
                $__custosHistogram46_0Area = $heights[$__custosHistogram46_0At] * $__custosHistogram46_0Width;
                if ($__custosHistogram46_0Area > $best) {
                    $best = $__custosHistogram46_0Area;
                }
                unset($__custosHistogram46_0Stack[$__custosHistogram46_0Top]);
            }
            $__custosHistogram46_0Stack[$__custosHistogram46_0Top] = $__custosHistogram46_0Position;
            $__custosHistogram46_0Top++;
        }
        while ($__custosHistogram46_0Top > 0) {
            $__custosHistogram46_0Top--;
            $__custosHistogram46_0At = $__custosHistogram46_0Stack[$__custosHistogram46_0Top];
            $__custosHistogram46_0Left = $__custosHistogram46_0Top === 0 ? 0 : $__custosHistogram46_0Stack[$__custosHistogram46_0Top - 1] + 1;
            $__custosHistogram46_0Width = $__custosHistogram46_0Count - $__custosHistogram46_0Left;
            $__custosHistogram46_0Area = $heights[$__custosHistogram46_0At] * $__custosHistogram46_0Width;
            if ($__custosHistogram46_0Area > $best) {
                $best = $__custosHistogram46_0Area;
            }
            unset($__custosHistogram46_0Stack[$__custosHistogram46_0Top]);
        }
        unset(
            $__custosHistogram46_0Count,
            $__custosHistogram46_0Bound,
            $__custosHistogram46_0Ordinal,
            $__custosHistogram46_0Key,
            $__custosHistogram46_0Value,
            $__custosHistogram46_0Ok,
            $__custosHistogram46_0Stack,
            $__custosHistogram46_0Top,
            $__custosHistogram46_0Position,
            $__custosHistogram46_0At,
            $__custosHistogram46_0Left,
            $__custosHistogram46_0Width,
            $__custosHistogram46_0Area
        );

        return $best;
    }
    unset(
        $__custosHistogram46_0Count,
        $__custosHistogram46_0Bound,
        $__custosHistogram46_0Ordinal,
        $__custosHistogram46_0Key,
        $__custosHistogram46_0Value,
        $__custosHistogram46_0Ok,
        $__custosHistogram46_0Stack,
        $__custosHistogram46_0Top,
        $__custosHistogram46_0Position,
        $__custosHistogram46_0At,
        $__custosHistogram46_0Left,
        $__custosHistogram46_0Width,
        $__custosHistogram46_0Area
    );

    $size = count($heights);
    $best = 0;
    for ($i = 0; $i < $size; ++$i) {
        $minimum = PHP_INT_MAX;
        for ($j = $i; $j < $size; ++$j) {
            if ($heights[$j] < $minimum) {
                $minimum = $heights[$j];
            }
            $area = $minimum * ($j - $i + 1);
            if ($area > $best) {
                $best = $area;
            }
        }
    }

    return $best;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
