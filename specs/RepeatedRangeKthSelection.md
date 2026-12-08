---
id: RepeatedRangeKthSelection
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeKthSelection

## Summary

Index repeated slice order statistics with persistent prefix frequencies instead of sorting every slice. O(q*w log w) repeated sorting can become O(n log n+q log n) time with O(n log n) auxiliary space, excluding output.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty result list, iterates over queries, assigns array_slice(values, query[0], query[1]) to a distinct local slice, globally sorts it ascending or descending with default flags, appends slice[query[2]], and returns the result. Require exact bodies, positional resolved builtin calls, distinct ordinary locals, by-value loops without key binding, and square-bracket indexes. Exclude reference callables, reference/default/variadic parameters, reference captures, captured algorithm-role locals, superglobals and extra work.

## Exceptions (no report)

Exclude arithmetic means, different rank expressions, reversed argument roles, custom sorting, named or unpacked arguments, keyed outputs and altered algorithms.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index repeated range ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.`

n is input cardinality, q is query count and w is slice cardinality. Ranks are zero-based positions after the selected sort direction. This bound concerns repeated work and does not promise every workload is faster.

## Fix

On PHP 8.0 or later offer a risky guarded whole-callable rewrite for nonreferenced integer input cells and exact nonreferenced query triples of nonnegative integer offsets, lengths, and ranks. Require at least two inputs and at least as many queries as inputs. Normalize input keys to insertion order. Clamp length by the remaining input cardinality before adding the offset, avoiding overflow. Require a nonempty clamped slice and a rank below its actual cardinality. Empty, out-of-range, negative, invalid-rank or unsupported slices execute the original algorithm after temporary cleanup, preserving its warnings, errors and coercions.

Compress distinct input integers into ordered ranks using native integer comparisons. Build persistent prefix frequency trees by copying only the nodes on each inserted rank's path. Answer a slice by subtracting its starting prefix frequencies from its ending prefix frequencies, descending to the requested zero-based rank plus one for ascending order. For descending order, convert rank to actual slice length minus one minus rank; after adding one for tree selection this is actual slice length minus rank. Perform this conversion only after the rank is validated against the clamped slice length. Preserve duplicate multiplicities, integer extremes, query order and duplicate queries. Bound node growth and indexes before allocating or adding; do not increment integer endpoints or create recursive reference cycles.

Reject comments, ticks and files with line-number magic constants. Generated locals must not collide with original cells. Eager validation and additional memory require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function rangeSelections(array $values, array $queries)
{
    $out = [];
    <warning descr="Index repeated range ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.">foreach ($queries as $query) {
        $slice = array_slice($values, $query[0], $query[1]);
        sort($slice);
        $out[] = $slice[$query[2]];
    }</warning>

    return $out;
}
```

## Divergences

Native rule; no upstream counterpart.
