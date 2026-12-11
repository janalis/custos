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

All roles use distinct ordinary locals. Count must resolve to the global builtin with one ordinary positional argument. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Keep a running maximum-subarray sum: quadratic scans can become O(n) time with O(1) auxiliary space.`

## Fix

Offer a risky guarded Kadane optimization on PHP 8.0 or later. Use it only for native integer lists with no reference cells. For a nonempty input of length n, require every value to lie between minus floor(PHP_INT_MAX / n) and plus floor(PHP_INT_MAX / n). Validate every element before processing the list. This bounds every contiguous sum and prevents either algorithm from overflowing into floating point. An empty input returns zero without dividing by zero.

Start the current and best sums at zero. Add each value to the current sum, reset negative current sums to zero, and retain the greatest current sum. Return zero for empty or all-negative lists, preserving the original allowance of an empty subarray. Unsupported values, reference cells, nonlists and unsafe integer magnitudes execute the original body after every generated temporary has been cleared. Preserve original comparisons, errors, object lifetimes, input keys and input pointers. Earlier input inspection is observable in principle, so the quick-fix requires risky opt-in. Fresh local names must avoid existing locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

```php
<?php

function maximumSum(array $values)
{
    $__custosMaximumSum42_0Count = \count($values);
    $__custosMaximumSum42_0Bound = $__custosMaximumSum42_0Count === 0 ? \PHP_INT_MAX : \intdiv(
        \PHP_INT_MAX,
        $__custosMaximumSum42_0Count
    );
    $__custosMaximumSum42_0Ok = true;
    $__custosMaximumSum42_0Ordinal = 0;
    foreach ($values as $__custosMaximumSum42_0Key => $__custosMaximumSum42_0Value) {
        if (
            $__custosMaximumSum42_0Key !== $__custosMaximumSum42_0Ordinal
            || !\is_int($__custosMaximumSum42_0Value)
            || $__custosMaximumSum42_0Value < -$__custosMaximumSum42_0Bound
            || $__custosMaximumSum42_0Value > $__custosMaximumSum42_0Bound
            || \ReflectionReference::fromArrayElement($values, $__custosMaximumSum42_0Key) !== null
        ) {
            $__custosMaximumSum42_0Ok = false;
            break;
        }
        $__custosMaximumSum42_0Ordinal++;
    }
    unset($__custosMaximumSum42_0Key, $__custosMaximumSum42_0Value);
    if ($__custosMaximumSum42_0Ok) {
        $__custosMaximumSum42_0Current = 0;
        $best = 0;
        foreach ($values as $__custosMaximumSum42_0Value) {
            $__custosMaximumSum42_0Current += $__custosMaximumSum42_0Value;
            if ($__custosMaximumSum42_0Current < 0) {
                $__custosMaximumSum42_0Current = 0;
            }
            if ($__custosMaximumSum42_0Current > $best) {
                $best = $__custosMaximumSum42_0Current;
            }
        }
        unset(
            $__custosMaximumSum42_0Count,
            $__custosMaximumSum42_0Bound,
            $__custosMaximumSum42_0Ordinal,
            $__custosMaximumSum42_0Key,
            $__custosMaximumSum42_0Value,
            $__custosMaximumSum42_0Ok,
            $__custosMaximumSum42_0Current
        );

        return $best;
    }
    unset(
        $__custosMaximumSum42_0Count,
        $__custosMaximumSum42_0Bound,
        $__custosMaximumSum42_0Ordinal,
        $__custosMaximumSum42_0Key,
        $__custosMaximumSum42_0Value,
        $__custosMaximumSum42_0Ok,
        $__custosMaximumSum42_0Current
    );

    $size = count($values);
    $best = 0;
    for ($i = 0; $i < $size; ++$i) {
        $sum = 0;
        for ($j = $i; $j < $size; ++$j) {
            $sum += $values[$j];
            if ($sum > $best) {
                $best = $sum;
            }
        }
    }

    return $best;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
