---
id: RepeatedRectangleSum
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedRectangleSum

## Summary

Build a two-dimensional prefix sum for repeated inclusive rectangle queries. Repeated cell scanning can become O(r*c+q) time with O(r*c) auxiliary space, excluding output.

## Detection

A complete function, method, or block closure has ordinary matrix-array and queries-array parameters. Its three statements initialize an empty result array, traverse queries by value without a key binding, and return the result.

Each query initializes a distinct sum to decimal zero, runs a row loop from query index zero through query index two inclusively, runs a column loop from query index one through query index three inclusively, and adds `matrix[row][column]` to the sum. Both loops use ordinary assignments, less-than-or-equal conditions, and increment by one. Append the sum after the row loop. The seven variable roles are distinct ordinary cells. All indexes use square brackets, with query offsets written as decimal integer zero through three.

Exclude references, defaults, variadics, reference returns, superglobals, the reserved this variable, altered bounds or operators, extra effects, and alternative bodies. Closure captures cannot refer to algorithm roles or use references.

## Exceptions (no report)

- E1. Other matrix accesses, loop directions, exclusive bounds, changed query offsets, altered accumulation, keyed results, and extra work are excluded.
- E2. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete query loop.
- Severity: warning.
- Message: `Index rectangle sums once: repeated cell scans can become O(r*c+q) time with O(r*c) auxiliary space.`

Here r and c are matrix dimensions and q is query count. The bound concerns repeated work and does not promise every small-rectangle workload is faster.

## Fix

None. For a rectangular list of non-negative integer rows whose total fits an integer, a hand-written version builds a two-dimensional prefix-sum table once, padded with a zero row and column, and answers each in-range query from four table cells. That takes O(r*c+q) time with O(r*c) extra memory. It is left to the developer because a safe automatic rewrite, which must validate the matrix and every query and keep the original loops for the rest, would add more code than it removes.

## Options

None.

## PHP versions

No version restriction.

## Examples

```php
<?php

function rectangle_sums(array $matrix, array $queries)
{
    $out = [];
    <warning descr="Index rectangle sums once: repeated cell scans can become O(r*c+q) time with O(r*c) auxiliary space.">foreach ($queries as $query) {
        $sum = 0;
        for ($row = $query[0]; $row <= $query[2]; ++$row) {
            for ($col = $query[1]; $col <= $query[3]; ++$col) {
                $sum += $matrix[$row][$col];
            }
        }
        $out[] = $sum;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
