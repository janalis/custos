---
id: QuadraticLongestZeroSumSubarray
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticLongestZeroSumSubarray

## Summary

Find the longest zero-sum interval by retaining the earliest position of each prefix sum.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(input), initializes the best length to zero, and visits starting indices in an outer counted loop. Each iteration initializes a sum to zero. An inner loop starts at that index, adds each value to the sum, and updates the best when the sum is strictly identical to zero (written in either operand order) and end minus start plus one is greater than the best. The callable returns the best length.

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Retain earliest prefix positions: quadratic zero-sum interval scans can become expected O(n) time with O(n) auxiliary space.`

## Fix

None. A single pass can map each running prefix sum to the first position where it occurred, starting with prefix zero at position minus one; whenever a prefix repeats, the distance to its first occurrence is a zero-sum interval. This takes expected linear time and linear extra memory. It holds for lists of integers whose prefix sums stay within the integer range. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function longestZeroSum(array $values)
{
    $size = count($values);
    $best = 0;
    <warning descr="Retain earliest prefix positions: quadratic zero-sum interval scans can become expected O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; ++$start) {
        $sum = 0;
        for ($end = $start; $end < $size; ++$end) {
            $sum += $values[$end];
            if (0 === $sum && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }</warning>

    return $best;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.

The strict zero-sum condition may instead be the sole outer condition, with its body containing only the length-improvement conditional and best-length assignment. Neither conditional may have an alternative branch.
