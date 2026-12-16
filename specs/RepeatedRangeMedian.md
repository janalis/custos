---
id: RepeatedRangeMedian
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeMedian

## Summary

Index repeated slice middle ranks with persistent prefix frequencies instead of sorting every slice. O(q*w log w) repeated sorting can become O(n log n+q log n) time with O(n log n) auxiliary space, excluding output.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty result list, iterates over queries, assigns array_slice(values, query[0], query[1]) to a distinct local slice, globally sorts it ascending or descending with default flags, appends slice[intdiv(count(slice), 2)], and returns the result. Require exact bodies, positional resolved builtin calls, distinct ordinary locals, by-value loops without key binding, and square-bracket indexes. Exclude reference callables, reference/default/variadic parameters, reference captures, captured algorithm-role locals, superglobals and extra work.

## Exceptions (no report)

- E1. Exclude arithmetic means, different rank expressions, reversed argument roles, custom sorting, named or unpacked arguments, keyed outputs and altered algorithms.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index repeated range middle ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.`

n is input cardinality, q is query count and w is slice cardinality. Select index floor(w/2) after the chosen sort direction; never average values. This bound concerns repeated work and does not promise every workload is faster.

## Fix

None. For integer values and pairs of nonnegative integer offsets and lengths held without references, compress the distinct values into ranks, then build one persistent frequency tree per prefix of the input, copying only the path of each inserted rank. A slice's middle value is found by descending both bounding trees at once and subtracting their counts until the requested rank is reached (floor(w/2)+1 for ascending order, w-floor(w/2) for descending). This takes O(n log n+q log n) time and O(n log n) extra memory. The rewrite is left to the developer because a safe automatic version would have to validate both arrays, bound the tree size and keep the original loop as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function rangeMedians(array $values, array $queries)
{
    $out = [];
    <warning descr="Index repeated range middle ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.">foreach ($queries as $query) {
        $slice = array_slice($values, $query[0], $query[1]);
        sort($slice);
        $out[] = $slice[intdiv(count($slice), 2)];
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
