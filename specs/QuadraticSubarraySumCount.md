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

All roles use distinct ordinary locals. Count resolves to the global builtin with one ordinary positional argument. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Count matching prefix sums: quadratic subarray-sum scans can become expected O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky prefix-frequency optimization on PHP 8.0 or later. Require a nonreference native integer list of length n. Let H be floor(PHP_INT_MAX / 2). Require n to be at most H, the target to lie between minus H and H, and, for nonempty inputs, every value to lie between minus floor(H / n) and plus floor(H / n). Check that n times (n + 1) divided by two fits in an integer, halving an even factor and testing with division before multiplication. Validate the entire input before processing it. Empty inputs return zero without dividing by zero.

Initialize the frequency of prefix zero to one. For each value, advance the prefix, add the frequency of prefix minus target to the answer, then increment the frequency of the current prefix. This counts every matching nonempty subarray, including overlapping matches and zero sums. The guards keep prefixes, differences, frequencies and the answer within integer bounds.

Unsupported values, references, nonlists or unsafe bounds execute the original body after every generated temporary has been cleared. Preserve comparisons, warnings, errors, object lifetimes, input keys and input pointers. Earlier inspection and additional storage require risky opt-in. Fresh generated names avoid existing locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

```php
<?php

function countSums(array $values, int $target)
{
    $__custosSumCount54_0Count = \count($values);
    $__custosSumCount54_0Half = \intdiv(\PHP_INT_MAX, 2);
    $__custosSumCount54_0Ok = $__custosSumCount54_0Count <= $__custosSumCount54_0Half && $target >= -$__custosSumCount54_0Half && $target <= $__custosSumCount54_0Half;
    if ($__custosSumCount54_0Ok) {
        $__custosSumCount54_0A = $__custosSumCount54_0Count;
        $__custosSumCount54_0B = $__custosSumCount54_0Count + 1;
        if ($__custosSumCount54_0A % 2 === 0) {
            $__custosSumCount54_0A = \intdiv($__custosSumCount54_0A, 2);
        } else {
            $__custosSumCount54_0B = \intdiv($__custosSumCount54_0B, 2);
        }
        if ($__custosSumCount54_0A > \intdiv(\PHP_INT_MAX, $__custosSumCount54_0B)) {
            $__custosSumCount54_0Ok = false;
        }
    }
    $__custosSumCount54_0Bound = $__custosSumCount54_0Count === 0 ? $__custosSumCount54_0Half : \intdiv(
        $__custosSumCount54_0Half,
        $__custosSumCount54_0Count
    );
    $__custosSumCount54_0Ordinal = 0;
    if ($__custosSumCount54_0Ok) {
        foreach ($values as $__custosSumCount54_0Key => $__custosSumCount54_0Value) {
            if (
                $__custosSumCount54_0Key !== $__custosSumCount54_0Ordinal
                || !\is_int($__custosSumCount54_0Value)
                || $__custosSumCount54_0Value < -$__custosSumCount54_0Bound
                || $__custosSumCount54_0Value > $__custosSumCount54_0Bound
                || \ReflectionReference::fromArrayElement($values, $__custosSumCount54_0Key) !== null
            ) {
                $__custosSumCount54_0Ok = false;
                break;
            }
            $__custosSumCount54_0Ordinal++;
        }
        unset($__custosSumCount54_0Key, $__custosSumCount54_0Value);
    }
    if ($__custosSumCount54_0Ok) {
        $__custosSumCount54_0Frequencies = array(0 => 1);
        $__custosSumCount54_0Prefix = 0;
        $answer = 0;
        foreach ($values as $__custosSumCount54_0Value) {
            $__custosSumCount54_0Prefix += $__custosSumCount54_0Value;
            $__custosSumCount54_0Needed = $__custosSumCount54_0Prefix - $target;
            if (isset($__custosSumCount54_0Frequencies[$__custosSumCount54_0Needed])) {
                $answer += $__custosSumCount54_0Frequencies[$__custosSumCount54_0Needed];
            }
            if (isset($__custosSumCount54_0Frequencies[$__custosSumCount54_0Prefix])) {
                $__custosSumCount54_0Frequencies[$__custosSumCount54_0Prefix]++;
            } else {
                $__custosSumCount54_0Frequencies[$__custosSumCount54_0Prefix] = 1;
            }
        }
        unset(
            $__custosSumCount54_0Count,
            $__custosSumCount54_0Half,
            $__custosSumCount54_0A,
            $__custosSumCount54_0B,
            $__custosSumCount54_0Bound,
            $__custosSumCount54_0Ordinal,
            $__custosSumCount54_0Key,
            $__custosSumCount54_0Value,
            $__custosSumCount54_0Ok,
            $__custosSumCount54_0Frequencies,
            $__custosSumCount54_0Prefix,
            $__custosSumCount54_0Needed
        );

        return $answer;
    }
    unset(
        $__custosSumCount54_0Count,
        $__custosSumCount54_0Half,
        $__custosSumCount54_0A,
        $__custosSumCount54_0B,
        $__custosSumCount54_0Bound,
        $__custosSumCount54_0Ordinal,
        $__custosSumCount54_0Key,
        $__custosSumCount54_0Value,
        $__custosSumCount54_0Ok,
        $__custosSumCount54_0Frequencies,
        $__custosSumCount54_0Prefix,
        $__custosSumCount54_0Needed
    );

    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; ++$i) {
        $sum = 0;
        for ($j = $i; $j < $size; ++$j) {
            $sum += $values[$j];
            if ($sum === $target) {
                ++$answer;
            }
        }
    }

    return $answer;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
