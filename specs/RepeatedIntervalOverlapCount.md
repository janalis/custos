---
id: RepeatedIntervalOverlapCount
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedIntervalOverlapCount

## Summary

Sort interval endpoints once instead of scanning every interval for each inclusive overlap query. Two binary searches replace O(n*q) repeated scans with O((n+q) log n) time and O(n) auxiliary space, excluding output.

## Detection

A complete function, method, or block closure has two ordinary array parameters: intervals followed by queries. Its body initializes an empty result array, traverses queries by value without a key binding, and returns the result. Each query initializes an ordinary counter to decimal zero, traverses intervals by value without a key binding, and appends the counter.

The interval loop contains only an if with the exact short-circuit condition interval index zero less than or equal to query index one, followed by interval index one greater than or equal to query index zero. Its body increments the counter by one. There are no alternative branches. Offsets use ordinary square brackets and decimal integer zero or one. All six variable roles are distinct ordinary cells. Parameters have no references, defaults, or variadics; the callable does not return by reference. Closure captures cannot refer to those roles or use reference capture.

## Exceptions (no report)

- E1. Exclude different bodies, endpoint indexes, comparison or boolean operators, reordered comparisons, reference iteration, shared roles, superglobals, the reserved this variable, and added effects.
- E2. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete outer query loop.
- Severity: warning.
- Message: `Sort endpoints once for overlap counts: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.`

Here n counts intervals and q counts queries. Integer comparisons have constant modeled cost.

## Fix

None. Sorting the interval starts and the interval ends once, then answering each query with two binary searches (starts at most the query end, minus ends strictly before the query start), gives O((n+q) log n) time with linear extra memory and keeps duplicate and touching endpoints exact. It holds when every interval and query is a two-entry list of integers with start not greater than end. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Diagnostics have no gating.

## Examples

```php
<?php

function overlap_counts(array $intervals, array $queries)
{
    $result = [];
    <warning descr="Sort endpoints once for overlap counts: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach ($intervals as $interval) {
            if ($interval[0] <= $query[1] && $interval[1] >= $query[0]) {
                ++$count;
            }
        }
        $result[] = $count;
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
