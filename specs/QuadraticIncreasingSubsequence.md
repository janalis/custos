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

All roles use distinct ordinary locals. Count and array_fill must resolve to the global builtins with ordinary positional arguments.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons, alternate loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Track minimal subsequence tails: quadratic increasing-subsequence length can become O(n log n) time with O(n) auxiliary space.`

## Fix

None. For a list of plain integers without references, keep an array of the smallest tail value for each subsequence length and binary-search the first tail that is not smaller than each new value, replacing it or appending when none is; the number of tails is the answer. This takes O(n log n) time and O(n) extra memory. The rewrite is left to the developer because a safe automatic version would have to validate the whole input and keep the original loops as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
