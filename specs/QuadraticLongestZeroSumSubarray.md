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

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Retain earliest prefix positions: quadratic zero-sum interval scans can become expected O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky prefix-position optimization on PHP 8.0 or later. Validate the full input as a native integer list without reference cells and with length n below PHP_INT_MAX. For nonempty inputs require every value to lie between minus floor(PHP_INT_MAX / n) and plus floor(PHP_INT_MAX / n). This keeps every original interval sum and every prefix within integer bounds. Empty inputs return zero without dividing by zero.

Record prefix zero at position minus one. For each position, advance the prefix. A previously seen prefix defines a zero-sum interval from its earliest occurrence; update the best length and keep that original occurrence. Record only prefixes not seen before. This preserves overlapping intervals and zero values. Length arithmetic remains within the input cardinality.

Unsupported inputs execute the original body after all generated temporaries have been cleared. Preserve comparisons, warnings, errors, object lifetimes, input keys and pointers. Earlier inspection and additional storage require risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

```php
<?php

function longestZeroSum(array $values)
{
    $__custosZeroLength46_0Count = \count($values);
    $__custosZeroLength46_0Bound = $__custosZeroLength46_0Count === 0 ? \PHP_INT_MAX : \intdiv(
        \PHP_INT_MAX,
        $__custosZeroLength46_0Count
    );
    $__custosZeroLength46_0Ok = $__custosZeroLength46_0Count < \PHP_INT_MAX;
    $__custosZeroLength46_0Ordinal = 0;
    if ($__custosZeroLength46_0Ok) {
        foreach ($values as $__custosZeroLength46_0Key => $__custosZeroLength46_0Value) {
            if (
                $__custosZeroLength46_0Key !== $__custosZeroLength46_0Ordinal
                || !\is_int($__custosZeroLength46_0Value)
                || $__custosZeroLength46_0Value < -$__custosZeroLength46_0Bound
                || $__custosZeroLength46_0Value > $__custosZeroLength46_0Bound
                || \ReflectionReference::fromArrayElement($values, $__custosZeroLength46_0Key) !== null
            ) {
                $__custosZeroLength46_0Ok = false;
                break;
            }
            $__custosZeroLength46_0Ordinal++;
        }
        unset($__custosZeroLength46_0Key, $__custosZeroLength46_0Value);
    }
    if ($__custosZeroLength46_0Ok) {
        $__custosZeroLength46_0Seen = array(0 => -1);
        $__custosZeroLength46_0Prefix = 0;
        $best = 0;
        for ($__custosZeroLength46_0Position = 0; $__custosZeroLength46_0Position < $__custosZeroLength46_0Count; $__custosZeroLength46_0Position++) {
            $__custosZeroLength46_0Prefix += $values[$__custosZeroLength46_0Position];
            if (isset($__custosZeroLength46_0Seen[$__custosZeroLength46_0Prefix])) {
                $__custosZeroLength46_0Length = $__custosZeroLength46_0Position - $__custosZeroLength46_0Seen[$__custosZeroLength46_0Prefix];
                if ($__custosZeroLength46_0Length > $best) {
                    $best = $__custosZeroLength46_0Length;
                }
            } else {
                $__custosZeroLength46_0Seen[$__custosZeroLength46_0Prefix] = $__custosZeroLength46_0Position;
            }
        }
        unset(
            $__custosZeroLength46_0Count,
            $__custosZeroLength46_0Bound,
            $__custosZeroLength46_0Ordinal,
            $__custosZeroLength46_0Key,
            $__custosZeroLength46_0Value,
            $__custosZeroLength46_0Ok,
            $__custosZeroLength46_0Seen,
            $__custosZeroLength46_0Prefix,
            $__custosZeroLength46_0Position,
            $__custosZeroLength46_0Length
        );

        return $best;
    }
    unset(
        $__custosZeroLength46_0Count,
        $__custosZeroLength46_0Bound,
        $__custosZeroLength46_0Ordinal,
        $__custosZeroLength46_0Key,
        $__custosZeroLength46_0Value,
        $__custosZeroLength46_0Ok,
        $__custosZeroLength46_0Seen,
        $__custosZeroLength46_0Prefix,
        $__custosZeroLength46_0Position,
        $__custosZeroLength46_0Length
    );

    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; ++$start) {
        $sum = 0;
        for ($end = $start; $end < $size; ++$end) {
            $sum += $values[$end];
            if (0 === $sum && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }

    return $best;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.

The strict zero-sum condition may instead be the sole outer condition, with its body containing only the length-improvement conditional and best-length assignment. Neither conditional may have an alternative branch.
