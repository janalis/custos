---
id: SortUsedForMedian
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForMedian

## Summary

Select the requested middle order statistic instead of sorting the entire array. Deterministic median-of-medians selection can replace O(n log n) full sorting with worst-case O(n) time and O(n) auxiliary space.

## Detection

The complete function has one ordinary array parameter without a reference, default or variadic binding and does not return by reference. Its only statements call the global sort or rsort on that parameter with default flags, then return the parameter's element at the global intdiv of its global count by the decimal integer two.

Every call has exact positional arguments, with no names, references or unpacking. The returned offset uses ordinary square brackets. The parameter is neither a superglobal nor the reserved this variable.

## Exceptions (no report)

- E1. Other bodies, retained sorted inputs, different ranks, arithmetic means, explicit sort flags, unresolved or shadowed builtins and reference parameters are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the sort or rsort call.
- Severity: warning.
- Message: `Select the middle value directly: O(n log n) full sorting can become worst-case O(n) time with O(n) auxiliary space.`

Here n is input cardinality. Integer comparisons have constant modeled cost. For even arrays the middle value is the one the original direction indexes, not the average of the two middle values.

## Fix

No quick-fix. For a nonempty array of integers held without references, a deterministic median-of-medians selection finds the value at the middle rank (rank n-1-floor(n/2) of the ascending order for rsort) in worst-case O(n) time and O(n) extra memory, partitioning around a pivot into lower, equal and upper groups. The rewrite is left to the developer because a safe automatic version would need the whole selection routine plus input validation and the original body as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function middle(array $values)
{
    <warning descr="Select the middle value directly: O(n log n) full sorting can become worst-case O(n) time with O(n) auxiliary space.">sort($values)</warning>;

    return $values[intdiv(count($values), 2)];
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
