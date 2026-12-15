---
id: RepeatedRangeExtremum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeExtremum

## Summary

Index repeated range minima or maxima instead of copying and scanning every slice. An iterative range tree can replace worst-case O(n*q) repeated work with O(n+q log n) time and O(n) auxiliary space, excluding output.

## Detection

The complete function has an ordinary values-array parameter followed by an ordinary queries-array parameter, with no references, defaults or variadics. Its only statements initialize a separate result array to empty, traverse queries by value with a plain query variable and no key binding, and return the result.

The loop's only statement appends the global minimum or maximum of a global array slice. That slice has exactly three positional arguments: the values array, the query's integer index zero and the query's integer index one. Calls have no names, reference arguments or unpacking. Values, queries, query and result variables are distinct, are not superglobals or the reserved this variable, and use ordinary square-bracket offsets. The function does not return by reference.

## Exceptions (no report)

- E1. Other bodies, changed inputs, reference iteration, different indexes, slice flags, named arguments, unresolved or shadowed builtins and aliased variable roles are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire foreach loop.
- Severity: warning.
- Message: `Index repeated range extrema: O(n*q) slicing and scanning can become O(n+q log n) time with O(n) auxiliary space.`

Here n is the values-array cardinality and q is the query count. Integer comparisons have constant modeled cost. Short ranges can retain direct scan cost rather than always paying for a logarithmic tree traversal.

## Fix

No quick-fix. Building a segment tree, or a sparse table, over the values once lets each query read the minimum or maximum of its clamped range in logarithmic time instead of slicing and scanning it, for O(n + q log n) time with linear extra memory. It holds for integer values and queries made of a nonnegative integer offset and a positive integer length, and pays off when there are at least as many queries as values. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Diagnostics have no gating.

## Examples

```php
<?php

function minima(array $values, array $queries)
{
    $result = [];
    <warning descr="Index repeated range extrema: O(n*q) slicing and scanning can become O(n+q log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $result[] = min(array_slice($values, $query[0], $query[1]));
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
