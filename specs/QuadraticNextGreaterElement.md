---
id: QuadraticNextGreaterElement
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticNextGreaterElement

## Summary

Replace repeated searches for the first later greater value with a monotonic stack.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(input), initializes an empty output array, and visits each index from zero in an outer counted loop. Each iteration initializes a candidate to null. An inner loop starts one index later and searches the remaining input. On a strictly greater value it assigns that value to the candidate and immediately breaks. The outer loop appends the candidate, and the callable returns the output.

All roles use distinct ordinary locals. Count resolves to the global builtin with one ordinary positional argument.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Resolve next-greater values with a monotonic stack: quadratic searches can become O(n) time with O(n) auxiliary space.`

## Fix

None. A hand-written version keeps a stack of positions whose next greater value is still unknown, with their values decreasing from bottom to top. Each new value pops and resolves every position holding a strictly smaller value, then pushes its own position, so every position enters and leaves the stack once: O(n) time with O(n) extra memory. It relies on a list with consecutive integer keys and integer values whose comparisons have no side effects. It is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function nextGreater(array $values)
{
    $size = count($values);
    $out = [];
    <warning descr="Resolve next-greater values with a monotonic stack: quadratic searches can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; ++$i) {
        $next = null;
        for ($j = $i + 1; $j < $size; ++$j) {
            if ($values[$j] > $values[$i]) {
                $next = $values[$j];
                break;
            }
        }
        $out[] = $next;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
