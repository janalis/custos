---
id: QuadraticInversionCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# QuadraticInversionCount

## Summary

Count earlier larger values with compressed ranks instead of comparing every pair of positions. A Fenwick frequency tree can replace O(n²) pair comparisons with O(n log n) time and O(n) auxiliary space.

## Detection

The complete function has one ordinary array parameter without a reference, default or variadic binding and does not return by reference. Its only statements initialize a separate total to decimal integer zero, store the input's global count in a local bound, run the nested loops and return the total.

The outer loop starts its index at decimal integer zero, increments it by one and continues while it is less than the saved bound. The inner loop starts its separate index at outer-index plus decimal integer one, increments it by one and uses the same strict bound. Its only statement increments the total when the input value at the outer index is strictly greater than the input value at the inner index. No else or elseif branches are allowed.

Input, total, bound and both indexes are distinct ordinary variable cells, not superglobals or the reserved this variable. Array offsets use square brackets. The count call has exactly one positional input argument, with no names, references or unpacking.

## Exceptions (no report)

- E1. Other bodies, changed loop boundaries, shared variable roles, different comparisons, duplicate-inclusive comparisons, additional effects, unresolved count calls and reference parameters are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire outer counted loop.
- Severity: warning.
- Message: `Count earlier larger ranks: O(n²) pair comparisons can become O(n log n) time with O(n) auxiliary space.`

Here n is the input cardinality. Integer comparisons and index arithmetic have constant modeled cost.

## Fix

No quick-fix. Sort a copy of the values to assign each distinct value a rank, then walk the list once with a Fenwick tree of rank frequencies: each element adds the number of earlier elements ranked strictly above it, for O(n log n) time and O(n) extra memory. This matches the original only for integer lists with keys zero through n-1, no reference elements and a total that cannot overflow. Checking those conditions at runtime and keeping the original loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function inversions(array $values)
{
    $total = 0;
    $n = count($values);
    <warning descr="Count earlier larger ranks: O(n²) pair comparisons can become O(n log n) time with O(n) auxiliary space.">for ($i = 0; $i < $n; ++$i) {
        for ($j = $i + 1; $j < $n; ++$j) {
            if ($values[$i] > $values[$j]) {
                ++$total;
            }
        }
    }</warning>

    return $total;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
