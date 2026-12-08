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

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Count matching prefix XORs: quadratic subarray scans can become expected O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky prefix-frequency optimization on PHP 8.0 or later. Validate the full input as a native integer list without reference cells and with length n below PHP_INT_MAX. Signed integer values and signed targets are supported, including integer extremes: XOR requires no arithmetic magnitude restriction. Check that the triangular interval count n times (n + 1) divided by two fits in an integer, halving an even factor and testing with division before multiplication. Empty inputs return zero.

Initialize prefix zero's frequency to one. For each value, XOR it into the prefix, add the frequency of prefix XOR target to the answer, then increment the current prefix frequency. Look up before inserting to exclude empty intervals while retaining overlapping matches and zero targets. The triangular guard bounds the answer and all frequency counters.

Unsupported inputs execute the original body after all generated temporaries have been cleared, preserving PHP coercions, warnings, errors, object lifetimes, keys and input pointers. Earlier inspection and additional storage require risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

Native rule; no upstream counterpart.
