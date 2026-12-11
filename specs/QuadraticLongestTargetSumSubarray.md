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

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Retain earliest prefix positions: quadratic target-sum interval scans can become expected O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky prefix-position optimization on PHP 8.0 or later. Validate the full input as a nonreference native integer list. Let H be floor(PHP_INT_MAX / 2). Require length n at most H, target between minus H and H, and, for nonempty inputs, every value between minus floor(H / n) and plus floor(H / n). These bounds keep original interval sums, prefixes, prefix-minus-target differences and lengths within integer range. Empty inputs return zero without dividing by zero.

Record prefix zero at position minus one. At each position advance the prefix, look up the earliest position of prefix minus target, and update the best interval length. Only after that lookup, record the current prefix if it has never appeared. Keep first occurrences, preserving overlaps, repeated prefixes and zero targets.

Unsupported inputs execute the original body after every generated temporary has been cleared. Preserve comparisons, warnings, errors, object lifetimes, input keys and pointers. Earlier inspection and extra storage require risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

```php
<?php

function longestTargetSum(array $values, int $target)
{
    $__custosTargetLength61_0Count = \count($values);
    $__custosTargetLength61_0Half = \intdiv(\PHP_INT_MAX, 2);
    $__custosTargetLength61_0Bound = $__custosTargetLength61_0Count === 0 ? $__custosTargetLength61_0Half : \intdiv(
        $__custosTargetLength61_0Half,
        $__custosTargetLength61_0Count
    );
    $__custosTargetLength61_0Ok = $__custosTargetLength61_0Count <= $__custosTargetLength61_0Half && $target >= -$__custosTargetLength61_0Half && $target <= $__custosTargetLength61_0Half;
    $__custosTargetLength61_0Ordinal = 0;
    if ($__custosTargetLength61_0Ok) {
        foreach ($values as $__custosTargetLength61_0Key => $__custosTargetLength61_0Value) {
            if (
                $__custosTargetLength61_0Key !== $__custosTargetLength61_0Ordinal
                || !\is_int($__custosTargetLength61_0Value)
                || $__custosTargetLength61_0Value < -$__custosTargetLength61_0Bound
                || $__custosTargetLength61_0Value > $__custosTargetLength61_0Bound
                || \ReflectionReference::fromArrayElement($values, $__custosTargetLength61_0Key) !== null
            ) {
                $__custosTargetLength61_0Ok = false;
                break;
            }
            $__custosTargetLength61_0Ordinal++;
        }
        unset($__custosTargetLength61_0Key, $__custosTargetLength61_0Value);
    }
    if ($__custosTargetLength61_0Ok) {
        $__custosTargetLength61_0Seen = array(0 => -1);
        $__custosTargetLength61_0Prefix = 0;
        $best = 0;
        for ($__custosTargetLength61_0Position = 0; $__custosTargetLength61_0Position < $__custosTargetLength61_0Count; $__custosTargetLength61_0Position++) {
            $__custosTargetLength61_0Prefix += $values[$__custosTargetLength61_0Position];
            $__custosTargetLength61_0Needed = $__custosTargetLength61_0Prefix - $target;
            if (isset($__custosTargetLength61_0Seen[$__custosTargetLength61_0Needed])) {
                $__custosTargetLength61_0Length = $__custosTargetLength61_0Position - $__custosTargetLength61_0Seen[$__custosTargetLength61_0Needed];
                if ($__custosTargetLength61_0Length > $best) {
                    $best = $__custosTargetLength61_0Length;
                }
            }
            if (!isset($__custosTargetLength61_0Seen[$__custosTargetLength61_0Prefix])) {
                $__custosTargetLength61_0Seen[$__custosTargetLength61_0Prefix] = $__custosTargetLength61_0Position;
            }
        }
        unset(
            $__custosTargetLength61_0Count,
            $__custosTargetLength61_0Bound,
            $__custosTargetLength61_0Ordinal,
            $__custosTargetLength61_0Key,
            $__custosTargetLength61_0Value,
            $__custosTargetLength61_0Ok,
            $__custosTargetLength61_0Seen,
            $__custosTargetLength61_0Prefix,
            $__custosTargetLength61_0Position,
            $__custosTargetLength61_0Length,
            $__custosTargetLength61_0Half,
            $__custosTargetLength61_0Needed
        );

        return $best;
    }
    unset(
        $__custosTargetLength61_0Count,
        $__custosTargetLength61_0Bound,
        $__custosTargetLength61_0Ordinal,
        $__custosTargetLength61_0Key,
        $__custosTargetLength61_0Value,
        $__custosTargetLength61_0Ok,
        $__custosTargetLength61_0Seen,
        $__custosTargetLength61_0Prefix,
        $__custosTargetLength61_0Position,
        $__custosTargetLength61_0Length,
        $__custosTargetLength61_0Half,
        $__custosTargetLength61_0Needed
    );

    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; ++$start) {
        $sum = 0;
        for ($end = $start; $end < $size; ++$end) {
            $sum += $values[$end];
            if ($sum === $target && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }

    return $best;
}
```

## Divergences

Native rule; no upstream counterpart.

The strict target-sum test may be an outer conditional containing only the length-improvement conditional and its best-length assignment. Neither conditional may have an alternative branch.
