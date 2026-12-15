---
id: RepeatedSetContainmentScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedSetContainmentScan

## Summary

Index strict membership once when a pure function checks that every needle occurs in a haystack array.

## Detection

A named function with two ordinary, nonreference array parameters, needles followed by haystack, has exactly two statements: iterate needles by value without a key variable, then return true. The loop body only returns false when the negation of a global in_array call is true. That call has exactly three ordinary positional arguments: the current needle, the haystack parameter and literal true for strict comparison. Needles, haystack and current value names differ and are not superglobals. The function does not return by reference, use variadic or default parameters, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Reference or keyed iteration, loose membership, different branches or returns, named arguments, unpacking, partial calls, shadowed functions and observable additional work are excluded.
- E2. This is set containment: repeated needle values do not consume haystack occurrences.

## Report

- Range: the foreach loop.
- Severity: warning.
- Message: `Index strict membership once: repeated scans can become expected O(n+m) set containment checks.`

Here n is the needle count and m is the haystack count. Expected constant-time hash access assumes bounded scalar width; hashing and storing strings also costs their byte lengths. The index needs space proportional to distinct haystack values and their stored string bytes.

## Fix

No quick-fix.

When both arrays hold only integers or strings and no element is a reference, the haystack can be turned into a lookup table once, keeping integers and strings apart so that 1 and '1' stay distinct, and each needle is then checked in constant time; the cost drops to the sum of both lengths at the price of a table as large as the haystack. Other values need the original strict scan, so a hand-written version must validate the inputs first and fall back. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function containsAll(array $needles, array $haystack)
{
    <warning descr="Index strict membership once: repeated scans can become expected O(n+m) set containment checks.">foreach ($needles as $needle) {
        if (!in_array($needle, $haystack, true)) {
            return false;
        }
    }</warning>

    return true;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
