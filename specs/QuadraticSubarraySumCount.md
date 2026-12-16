---
id: QuadraticSubarraySumCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticSubarraySumCount

## Summary

Replace a canonical quadratic count of subarrays having a target sum with prefix-sum frequencies.

## Detection

A function, method or block closure takes an ordinary array parameter and an ordinary integer target parameter. Its complete body caches count(input), initializes an answer to zero, and visits each starting index in an outer counted loop. Each outer iteration initializes a running sum to zero. An inner counted loop starts at the outer index and visits the remaining indices, adding each input value to the running sum. When the running sum is strictly identical to the target, the answer is incremented. The running sum and the target may be written on either side of that test. The callable returns the answer.

All roles use distinct ordinary locals. Count resolves to the global builtin with one ordinary positional argument.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Count matching prefix sums: quadratic subarray-sum scans can become expected O(n) time with O(n) auxiliary space.`

## Fix

None. Keep a running prefix sum and a frequency map of the prefix sums seen so far, starting with zero seen once; for each value, add the count of prefix minus target to the answer before recording the current prefix. That takes expected O(n) time and O(n) extra memory. It matches the original only for lists of integers without reference elements whose sums cannot overflow into floats. Checking those conditions at runtime and keeping the original loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function countSums(array $values, int $target)
{
    $size = count($values);
    $answer = 0;
    <warning descr="Count matching prefix sums: quadratic subarray-sum scans can become expected O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; ++$i) {
        $sum = 0;
        for ($j = $i; $j < $size; ++$j) {
            $sum += $values[$j];
            if ($sum === $target) {
                ++$answer;
            }
        }
    }</warning>

    return $answer;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
