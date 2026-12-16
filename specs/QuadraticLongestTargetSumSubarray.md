---
id: QuadraticLongestTargetSumSubarray
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticLongestTargetSumSubarray

## Summary

Find the longest target-sum interval using earliest prefix positions.

## Detection

A function, method or block closure takes an ordinary array parameter and an ordinary integer target parameter. Its complete body caches count(input), initializes the best length to zero, and visits starting indices in an outer counted loop. Each iteration initializes a sum to zero. An inner loop starts at that index, adds each value, and updates the best when the sum is strictly identical to the target and end minus start plus one exceeds the best. The sum and the target may be written on either side of that identity test. The callable returns the best length.

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Retain earliest prefix positions: quadratic target-sum interval scans can become expected O(n) time with O(n) auxiliary space.`

## Fix

None. A hand-written version walks the list once with a running prefix sum and a hash map from each prefix sum to the earliest position where it appeared, starting with sum zero at position minus one. At each position it looks up the current prefix minus the target, keeps the longest distance found, and records the current prefix only if it is new. That takes expected O(n) time with O(n) extra memory, for integer values whose sums cannot overflow. It is left to the developer because a safe automatic rewrite, which must validate the input and keep the original loops for other values, would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function longestTargetSum(array $values, int $target)
{
    $size = count($values);
    $best = 0;
    <warning descr="Retain earliest prefix positions: quadratic target-sum interval scans can become expected O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; ++$start) {
        $sum = 0;
        for ($end = $start; $end < $size; ++$end) {
            $sum += $values[$end];
            if ($sum === $target && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }</warning>

    return $best;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.

The strict target-sum test may be an outer conditional containing only the length-improvement conditional and its best-length assignment. Neither conditional may have an alternative branch.
