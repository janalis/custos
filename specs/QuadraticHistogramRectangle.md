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

Count must resolve to the global builtin with one ordinary positional argument, and the sentinel must resolve to the global constant. All roles use distinct ordinary locals.

The running minimum update may instead assign resolved global `min(current minimum, current height)` in that exact argument order. The best-area update may independently assign resolved global `max(current best, current area)` in that exact order. Either or both assignments are supported. Require two ordinary positional arguments without unpacking or reference arguments and the same distinct local roles. The complete-body requirement remains unchanged.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Resolve histogram spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.`

## Fix

None. A single pass can keep the positions of unresolved bars on a stack of increasing heights; each lower bar pops the taller bars before it and measures their rectangles against the new stack top, and the bars left at the end are measured against the input length. Every bar is pushed and popped once, so the scan takes linear time and linear extra memory. It holds for lists of nonnegative integers whose areas stay within the integer range. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
