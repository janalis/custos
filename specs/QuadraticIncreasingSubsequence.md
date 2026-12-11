---
id: QuadraticIncreasingSubsequence
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticIncreasingSubsequence

## Summary

Replace a canonical quadratic dynamic program for strictly increasing subsequence length with binary searches over minimal tails.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body assigns the input count to a fresh length local, initializes a lengths array with array_fill(0, length, 1), and initializes a best length to zero. An outer counted loop visits indices from zero through length minus one. An inner counted loop visits earlier indices. When an earlier input value is strictly smaller than the current input value and its subsequence length plus one exceeds the current length, the program assigns that earlier length plus one to the current length. After the inner loop, it replaces the best length with the current length only when the current length is greater. The callable returns the best length. A second exact form tests only whether the earlier value is smaller, assigns max(current length, earlier length + 1), then assigns max(best length, current length) after the inner loop. Both max calls must resolve to the global builtin with two ordinary positional arguments.

All roles use distinct ordinary locals. Count and array_fill must resolve to the global builtins with ordinary positional arguments. References, defaults, variadics, extra statements, alternate comparisons, alternate loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Track minimal subsequence tails: quadratic increasing-subsequence length can become O(n log n) time with O(n) auxiliary space.`

## Fix

Offer a risky guarded tails optimization on PHP 8.0 or later. Use it only for native integer lists with no reference cells and a length below PHP_INT_MAX. Validate the entire input before processing it. Other arrays execute the original body after all generated temporaries have been cleared, preserving PHP comparisons, warnings, errors and object lifetimes.

For each integer, binary-search the first tail greater than or equal to it. Replace that tail, or append when every existing tail is smaller. Equal values never extend the subsequence. Return the number of tails; an empty input returns zero. Compute midpoints without overflowing and preserve input keys and pointers. The fast path may inspect values earlier and uses extra storage, so the quick-fix requires risky opt-in. Fresh generated names must avoid existing locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

## Examples

```php
<?php

function increasingLength(array $values)
{
    $size = count($values);
    $lengths = array_fill(0, $size, 1);
    $best = 0;
    <warning descr="Track minimal subsequence tails: quadratic increasing-subsequence length can become O(n log n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; ++$i) {
        for ($j = 0; $j < $i; ++$j) {
            if ($values[$j] < $values[$i] && $lengths[$j] + 1 > $lengths[$i]) {
                $lengths[$i] = $lengths[$j] + 1;
            }
        }
        if ($lengths[$i] > $best) {
            $best = $lengths[$i];
        }
    }</warning>

    return $best;
}
```

```php
<?php

function increasingLength(array $values)
{
    $__custosLIS48_0Count = \count($values);
    $__custosLIS48_0Ok = $__custosLIS48_0Count < \PHP_INT_MAX;
    $__custosLIS48_0Ordinal = 0;
    if ($__custosLIS48_0Ok) {
        foreach ($values as $__custosLIS48_0Key => $__custosLIS48_0Value) {
            if (
                $__custosLIS48_0Key !== $__custosLIS48_0Ordinal
                || !\is_int($__custosLIS48_0Value)
                || \ReflectionReference::fromArrayElement($values, $__custosLIS48_0Key) !== null
            ) {
                $__custosLIS48_0Ok = false;
                break;
            }
            $__custosLIS48_0Ordinal++;
        }
        unset($__custosLIS48_0Key, $__custosLIS48_0Value);
    }
    if ($__custosLIS48_0Ok) {
        $__custosLIS48_0Tails = array();
        $__custosLIS48_0Length = 0;
        foreach ($values as $__custosLIS48_0Value) {
            $__custosLIS48_0Left = 0;
            $__custosLIS48_0Right = $__custosLIS48_0Length;
            while ($__custosLIS48_0Left < $__custosLIS48_0Right) {
                $__custosLIS48_0Middle = $__custosLIS48_0Left + \intdiv(
                    $__custosLIS48_0Right - $__custosLIS48_0Left,
                    2
                );
                if ($__custosLIS48_0Tails[$__custosLIS48_0Middle] < $__custosLIS48_0Value) {
                    $__custosLIS48_0Left = $__custosLIS48_0Middle + 1;
                } else {
                    $__custosLIS48_0Right = $__custosLIS48_0Middle;
                }
            }
            $__custosLIS48_0Tails[$__custosLIS48_0Left] = $__custosLIS48_0Value;
            if ($__custosLIS48_0Left === $__custosLIS48_0Length) {
                $__custosLIS48_0Length++;
            }
        }
        $best = $__custosLIS48_0Length;
        unset(
            $__custosLIS48_0Count,
            $__custosLIS48_0Ordinal,
            $__custosLIS48_0Key,
            $__custosLIS48_0Value,
            $__custosLIS48_0Ok,
            $__custosLIS48_0Tails,
            $__custosLIS48_0Length,
            $__custosLIS48_0Left,
            $__custosLIS48_0Right,
            $__custosLIS48_0Middle
        );

        return $best;
    }
    unset(
        $__custosLIS48_0Count,
        $__custosLIS48_0Ordinal,
        $__custosLIS48_0Key,
        $__custosLIS48_0Value,
        $__custosLIS48_0Ok,
        $__custosLIS48_0Tails,
        $__custosLIS48_0Length,
        $__custosLIS48_0Left,
        $__custosLIS48_0Right,
        $__custosLIS48_0Middle
    );

    $size = count($values);
    $lengths = array_fill(0, $size, 1);
    $best = 0;
    for ($i = 0; $i < $size; ++$i) {
        for ($j = 0; $j < $i; ++$j) {
            if ($values[$j] < $values[$i] && $lengths[$j] + 1 > $lengths[$i]) {
                $lengths[$i] = $lengths[$j] + 1;
            }
        }
        if ($lengths[$i] > $best) {
            $best = $lengths[$i];
        }
    }

    return $best;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
