---
id: RepeatedRangeValueFrequency
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeValueFrequency

## Summary

Index value positions once instead of slicing and counting each queried range. Repeated O(q*w) copying and strict comparisons can become expected O(n+q log n) time with O(n) auxiliary space, excluding output.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty output list. For every query it initializes an integer counter to zero, iterates over global array_slice(values, query[0], query[1]), increments the counter when the value is strictly identical to query[2], appends the counter and returns the output. Also accept a separate slice assignment adjacent to the counter initialization in either order, followed by iteration over that distinct slice variable. There is no intervening work, other use or capture of the materialized slice. Require exact bodies, distinct ordinary locals, positional resolved builtin arguments, square-bracket query indexes and by-value loops without key binding. Exclude reference callables, defaults, variadics, reference parameters, any reference captures, captured algorithm-role locals and superglobals. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

- E1. Exclude loose equality, reversed operands, different tuple indexes, additional slice arguments, keyed output, altered increments, extra effects and other unrecognized shapes.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range value positions: repeated slicing and counting can become expected O(n+q log n) time with O(n) auxiliary space.`

n is input cardinality, q is query count and w is slice cardinality. Expected hash access assumes ordinary average-case table behavior. Encoding and hashing strings cost time proportional to their byte lengths. The complexity estimate models element counts rather than string bytes and does not promise every workload is faster.

## Fix

None. A faster version can be written by hand: record, for each distinct value, the sorted list of positions where it occurs, then answer each query by binary-searching the start and end of its clamped range in the needle's list and subtracting. This takes O(n + q*log(n)) time with O(n) extra memory, but it only matches the strict comparison when values and needles are integers or strings kept apart by type, and queries hold non-negative integer offsets and lengths without references. Guarding every other input automatically would add more code than the loops it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no explicit gating.

## Examples

```php
<?php

function rangeCounts(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range value positions: repeated slicing and counting can become expected O(n+q log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value === $query[2]) {
                ++$count;
            }
        }
        $out[] = $count;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
