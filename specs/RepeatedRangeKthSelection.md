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

- E1. Exclude arithmetic means, different rank expressions, reversed argument roles, custom sorting, named or unpacked arguments, keyed outputs and altered algorithms.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index repeated range ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.`

n is input cardinality, q is query count and w is slice cardinality. Ranks are zero-based positions after the selected sort direction. This bound concerns repeated work and does not promise every workload is faster.

## Fix

None.

When the values are plain integers and the queries are well-formed offset, length and rank triples, the values can be compressed to ranks once and indexed with persistent prefix frequency trees, so each query walks one path of the difference between two prefixes instead of copying and sorting its slice. That costs O(n log n) to build and O(log n) per query, but needs careful bounds on offsets, lengths and ranks and a fallback to the original loop for anything else. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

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

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
