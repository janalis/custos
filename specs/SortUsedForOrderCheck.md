---
id: SortUsedForOrderCheck
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForOrderCheck

## Summary

Check neighboring integers instead of sorting a copy solely to test whether a list is already ordered.

## Detection

A named function with one ordinary, nonreference array parameter has exactly three statements: copy the parameter into a distinct local variable, call the global sort or rsort function with exactly that copy as one ordinary positional argument, and return a strict identity comparison between the copy and original parameter, in either operand order. The function does not return by reference, use a variadic or default parameter, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Reference assignments, extra sort arguments, named arguments, unpacking, partial calls, shadowed functions, loose comparisons, reused copies, different operands and observable additional work are excluded.
- E2. The rule does not claim that sorting arbitrary PHP values is equivalent to neighboring-value comparisons.

## Report

- Range: the sort call.
- Severity: warning.
- Message: `Check adjacent integers: sorting a copy can become an O(n) order check with O(1) auxiliary space.`

Here n is the input element count. The original operation includes a copy and sort; the replacement does not claim to change arbitrary mixed-value sort behavior.

## Fix

No quick-fix.

When the input is a zero-based list of plain integers with no referenced elements, a single pass that compares each value with the previous one answers the same question in linear time without copying or sorting. Lists with other keys, non-integer values or references still need the original comparison, so a hand-written version must check those inputs first and fall back. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function ordered(array $items)
{
    $copy = $items;
    <warning descr="Check adjacent integers: sorting a copy can become an O(n) order check with O(1) auxiliary space.">sort($copy)</warning>;

    return $copy === $items;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
