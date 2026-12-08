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

Other matrix accesses, loop directions, exclusive bounds, changed query offsets, altered accumulation, keyed results, and extra work are excluded. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete query loop.
- Severity: warning.
- Message: `Index rectangle sums once: repeated cell scans can become O(r*c+q) time with O(r*c) auxiliary space.`

Here r and c are matrix dimensions and q is query count. The bound concerns repeated work and does not promise every small-rectangle workload is faster.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-body replacement when there are no body comments, ticks, or explicit line-number constants in the file. Preserve the callable declaration and captures. Require at least two cells and at least two queries.

The matrix must be a nonempty rectangular list of nonempty row lists containing nonnegative integers. Neither rows nor cells may be references. Check that the total of all cells fits within PHP_INT_MAX before constructing prefixes. Guard dimension increments and the product of padded dimensions before allocation.

Queries must be nonreferenced exact four-entry arrays with indexes zero through three, all integer, with ordered nonnegative row and column endpoints strictly inside the matrix dimensions. Unsupported, reversed, negative, out-of-range, malformed, or referenced input executes the original body after private-local cleanup. Do not clamp invalid rectangles. Retain original warnings, errors, coercions, overflow behavior, and object destruction order.

Build a padded zero row and column. Each prefix cell is the current row's running total plus the previous row's prefix at the same column. Nonnegative cells and the checked whole total bound every addition. Answer a rectangle as the difference of two vertical-strip sums: subtract the prefix above its row band from the lower prefix at each column boundary, then subtract the narrower strip from the wider one. This avoids overflowing intermediate sums. Both rectangles and results retain original order and multiplicity.

Generated locals do not collide with source locals or captures. No global helper or recursive reference cycle is introduced. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no restriction. Quick-fixes require PHP 8.0 or newer.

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

Native custos rule; no upstream counterpart or conformance requirement.
