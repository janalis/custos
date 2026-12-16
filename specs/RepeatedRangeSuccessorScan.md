---
id: RepeatedRangeSuccessorScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeSuccessorScan

## Summary

Index repeated range-successor queries instead of scanning each slice. Repeated work can become O((n + q) log(n + q)) time with O(n + q) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a best value to null and traverse global array_slice(values, query[0], query[1]). If a value is at least query[2] and the best is identical to null (in either operand order) or the value is strictly smaller than the best, assign that value to the best. Append the best after traversal and return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals.

The slice may be assigned to a distinct local adjacent to the best initializer, in either order, followed by the traversal and append. Exclude other uses, aliases and captures of the slice local.

## Exceptions (no report)

- E1. Exclude altered comparisons, bounds, operands, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range successors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

None. Answering the queries offline gives O((n+q) log(n+q)) time with linear extra memory: sort the values and the queries by descending value and threshold, activate each value in a minimum segment tree over the original positions once it reaches the current threshold, and read each slice's smallest active value from the tree, restoring the original query order at the end. It holds for integer values and integer query triples with nonnegative offsets and lengths, and needs at least as many queries as values to pay off. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction.

## Examples

```php
<?php

function successors(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range successors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.">foreach ($queries as $query) {
        $best = null;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value >= $query[2] && (null === $best || $value < $best)) {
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
