---
id: QuadraticSubarrayXorCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticSubarrayXorCount

## Summary

Count target-XOR subarrays using prefix frequencies instead of visiting every interval.

## Detection

A function, method or block closure takes an ordinary array parameter and an ordinary integer target parameter. Its complete body caches count(input), initializes an answer to zero, and visits starting indices in an outer counted loop. Each iteration initializes a mask to zero. An inner loop starts at that index, XORs each input value into the mask, and increments the answer when the mask is strictly identical to the target. The mask and the target may be written on either side of that test. The callable returns the answer.

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Count matching prefix XORs: quadratic subarray scans can become expected O(n) time with O(n) auxiliary space.`

## Fix

None. Keep a running prefix XOR and a frequency map of the prefixes seen so far, starting with zero seen once; for each value, add the count of prefix XOR target to the answer before recording the current prefix. That takes expected O(n) time and O(n) extra memory. It matches the original only for lists of integers without reference elements, and only while the number of intervals fits in an integer. Checking those conditions at runtime and keeping the original loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function xorCount(array $values, int $target)
{
    $size = count($values);
    $answer = 0;
    <warning descr="Count matching prefix XORs: quadratic subarray scans can become expected O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; ++$start) {
        $mask = 0;
        for ($end = $start; $end < $size; ++$end) {
            $mask ^= $values[$end];
            if ($mask === $target) {
                ++$answer;
            }
        }
    }</warning>

    return $answer;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
