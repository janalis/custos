---
id: RepeatedRangePredecessorScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangePredecessorScan

## Summary

Index repeated range-predecessor queries instead of scanning each slice. Repeated work can become O((n + q) log(n + q)) time with O(n + q) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a best value to null and traverse global array_slice(values, query[0], query[1]). If a value is at most query[2] and the best is identical to null (in either operand order) or the value is strictly greater than the best, assign that value to the best. Append the best after traversal and return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals.

The slice may be assigned to a distinct local adjacent to the best initializer, in either order, followed by the traversal and append. Exclude other uses, aliases and captures of the slice local.

## Exceptions (no report)

- E1. Exclude altered comparisons, bounds, operands, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range predecessors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

None. Answer the queries offline: sort the values and the queries by threshold, insert each value into a maximum segment tree indexed by its original position once its value is at or below the current threshold, then ask the tree for the maximum over the query's clipped position range, for O((n + q) log(n + q)) time and O(n + q) extra memory. This only matches the original for integer values and well-formed integer queries without reference elements. Validating that at runtime, restoring the original query order and keeping the original loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function predecessors(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range predecessors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.">foreach ($queries as $query) {
        $best = null;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value <= $query[2] && (null === $best || $value > $best)) {
                $best = $value;
            }
        }
        $out[] = $best;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
