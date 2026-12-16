---
id: QuadraticMaximumSubarray
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticMaximumSubarray

## Summary

Replace a canonical quadratic maximum-subarray scan with a linear running sum.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(input), initializes the best sum to zero, and visits each starting index in an outer counted loop. Each outer iteration initializes a running sum to zero. An inner counted loop starts at the outer index and visits the remaining indices, adding each input value to the running sum. When the running sum exceeds the best sum, it assigns the running sum to the best. The callable returns the best sum.

All roles use distinct ordinary locals. Count must resolve to the global builtin with one ordinary positional argument.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Keep a running maximum-subarray sum: quadratic scans can become O(n) time with O(1) auxiliary space.`

## Fix

None. Kadane's algorithm finds the same answer in one pass: keep a current sum that restarts at zero whenever it goes negative, and raise the best sum whenever the current sum exceeds it, for O(n) time and O(1) extra space. It matches the original only for lists of integers small enough that no contiguous sum overflows into a float, and with no reference elements. Checking those conditions at runtime and keeping the original loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function maximumSum(array $values)
{
    $size = count($values);
    $best = 0;
    <warning descr="Keep a running maximum-subarray sum: quadratic scans can become O(n) time with O(1) auxiliary space.">for ($i = 0; $i < $size; ++$i) {
        $sum = 0;
        for ($j = $i; $j < $size; ++$j) {
            $sum += $values[$j];
            if ($sum > $best) {
                $best = $sum;
            }
        }
    }</warning>

    return $best;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
