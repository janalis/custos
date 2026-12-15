---
id: SortUsedForTopK
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForTopK

## Summary

Retain only the requested sorted prefix instead of sorting every input value. A bounded heap can replace O(n log n) full sorting with O(n log(k+1)) time and O(k) heap storage when the input contains more than k values.

## Detection

The complete function has one ordinary array parameter without a reference, default or variadic binding, and does not return by reference. Its only statements call the global sort or rsort on that parameter with default flags, then return the global array_slice of that same parameter at decimal integer offset zero with a positive decimal integer literal length.

The requested length has no leading zero, separators or sign and is at most the signed 64-bit integer maximum. Calls use exact positional arguments, without names, references or unpacking. The parameter is neither a superglobal nor the reserved this variable.

## Exceptions (no report)

- E1. Other function bodies, retained sorted inputs, different offsets, nonpositive or computed lengths, other sort modes, unresolved or shadowed builtins and reference parameters are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the sort or rsort call.
- Severity: warning.
- Message: `Retain only the requested sorted prefix: O(n log n) full sorting can become O(n log(k+1)) time with O(k) heap storage.`

Here n is input cardinality and k is the requested positive count. Integer comparisons have constant modeled cost.

## Fix

No quick-fix. Keep a heap of at most k values while scanning the input once (a max-heap of the smallest values for sort, a min-heap of the largest for rsort), then sort that heap and return it, for O(n log(k+1)) time and O(k) extra memory. The result only matches the original for integer values without reference elements. Checking those conditions at runtime and keeping the original sort as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function smallest_three(array $values)
{
    <warning descr="Retain only the requested sorted prefix: O(n log n) full sorting can become O(n log(k+1)) time with O(k) heap storage.">sort($values)</warning>;

    return array_slice($values, 0, 3);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
