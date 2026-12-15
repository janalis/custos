---
id: QuadraticTwoSumSearch
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# QuadraticTwoSumSearch

## Summary

Look up integer complements instead of testing every pair of positions. A hash set can replace O(n²) pair searching with expected O(n) time and O(n) auxiliary space.

## Detection

The complete function has an ordinary array parameter followed by an integer target parameter, with no references, defaults or variadics. Its only statements store the input's global count in a local bound, run the nested loops and return false. The function does not return by reference.

The outer loop starts its index at decimal integer zero, increments it by one and continues while it is less than the saved bound. The inner loop starts its separate index at outer-index plus decimal integer one, increments it by one and uses the same strict bound. Its only statement returns true when the sum of the input values at the outer and inner indexes, in that order, is strictly identical to the target. The sum and the target may stand on either side of that identity test. No else or elseif branches are allowed.

Input, target, bound and both indexes are distinct ordinary variable cells, not superglobals or the reserved this variable. Array offsets use square brackets. The count call has exactly one positional input argument, with no names, references or unpacking.

## Exceptions (no report)

- E1. Other bodies, changed loop boundaries, shared index roles, different arithmetic, loose comparisons, additional effects, unresolved count calls and reference parameters are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire outer counted loop.
- Severity: warning.
- Message: `Look up integer complements: O(n²) pair searching can become expected O(n) time with O(n) auxiliary space.`

Here n is the input cardinality. Hash lookups assume expected constant-time access, and integer arithmetic has constant modeled cost.

## Fix

No quick-fix. A faster version can be written by hand: walk the values once, look up whether the target minus the current value is already in a hash set of earlier values, and only then add the current value. This runs in expected O(n) time with O(n) extra memory, but it is only equivalent when every value is an integer, the input is a plain list without references and the complement cannot overflow. Guarding all of that automatically would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no gating.

## Examples

```php
<?php

function has_pair(array $values, int $target)
{
    $n = count($values);
    <warning descr="Look up integer complements: O(n²) pair searching can become expected O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $n; ++$i) {
        for ($j = $i + 1; $j < $n; ++$j) {
            if ($values[$i] + $values[$j] === $target) {
                return true;
            }
        }
    }</warning>

    return false;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
