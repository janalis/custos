---
id: RepeatedRangeSum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeSum

## Summary

Precompute prefix totals instead of repeatedly copying and summing arbitrary ranges. Worst-case O(n*q) repeated slice work can become O(n+q) time with O(n) auxiliary space, excluding output.

## Detection

The complete function has an ordinary values-array parameter followed by an ordinary queries-array parameter, with no references, defaults or variadics. Its only statements initialize a separate result array to empty, traverse queries by value with a plain query variable and no key binding, and return the result.

The loop's only statement appends the global sum of a global array slice. That slice has exactly three positional arguments: the values array, the query's integer index zero and the query's integer index one. Calls have no names, reference arguments or unpacking. Values, queries, query and result variables are distinct, are not superglobals or the reserved this variable, and use ordinary square-bracket offsets. The function does not return by reference.

## Exceptions (no report)

- E1. Other bodies, changed inputs, reference iteration, different indexes, slice flags, named arguments, unresolved or shadowed builtins and aliased variable roles are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire foreach loop.
- Severity: warning.
- Message: `Precompute range totals: O(n*q) repeated slicing and summing can become O(n+q) time with O(n) auxiliary space.`

Here n is the values-array cardinality and q is the query count. Integer addition and subtraction have constant modeled cost.

## Fix

No quick-fix. For non-negative integer values whose total fits an integer, a hand-written version builds the running totals once, starting with zero, and answers each query as the difference between the totals at its end and at its offset, after clamping both to the array size. That takes O(n+q) time with O(n) extra memory. It is left to the developer because a safe automatic rewrite, which must validate every value and query and keep the original loop for the rest, would add more code than it removes.

## Options

None.

## PHP versions

No version restriction.

## Examples

```php
<?php

function totals(array $values, array $queries)
{
    $result = [];
    <warning descr="Precompute range totals: O(n*q) repeated slicing and summing can become O(n+q) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $result[] = array_sum(array_slice($values, $query[0], $query[1]));
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
