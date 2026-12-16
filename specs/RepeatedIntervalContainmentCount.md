---
id: RepeatedIntervalContainmentCount
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedIntervalContainmentCount

## Summary

Sort interval endpoints once instead of scanning every interval for each inclusive containment query. Two binary searches replace O(n*q) repeated scans with O((n+q) log(n+q)) time and O(n+q) auxiliary space, excluding output.

## Detection

A complete function, method, or block closure has two ordinary array parameters: intervals followed by queries. Its body initializes an empty result array, traverses queries by value without a key binding, and returns the result. Each query initializes an ordinary counter to decimal zero, traverses intervals by value without a key binding, and appends the counter.

The interval loop contains only an if with the exact short-circuit condition interval index zero greater than or equal to query index zero, followed by interval index one less than or equal to query index one. Its body increments the counter by one. There are no alternative branches. Offsets use ordinary square brackets and decimal integer zero or one. All six variable roles are distinct ordinary cells. Parameters have no references, defaults, or variadics; the callable does not return by reference. Closure captures cannot refer to those roles or use reference capture.

## Exceptions (no report)

- E1. Exclude different bodies, endpoint indexes, comparison or boolean operators, reordered comparisons, reference iteration, shared roles, superglobals, the reserved this variable, and added effects.
- E2. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete outer query loop.
- Severity: warning.
- Message: `Sweep sorted endpoints for containment counts: O(n*q) scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.`

Here n counts intervals and q counts queries. Integer comparisons have constant modeled cost.

## Fix

None. A faster version can be written by hand as an offline sweep: sort the intervals and the queries by descending start, add each interval's end to a Fenwick tree over compressed end ranks once its start is reached, count the inserted ends not beyond each query's end, and restore the original query order. This takes O((n+q)*log(n+q)) time with O(n+q) extra memory, but it only matches the original for plain two-element integer pairs with ordered endpoints and no references. Guarding every other input automatically would add far more code than the loops it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no gating.

## Examples

```php
<?php

function containment_counts(array $intervals, array $queries)
{
    $result = [];
    <warning descr="Sweep sorted endpoints for containment counts: O(n*q) scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach ($intervals as $interval) {
            if ($interval[0] >= $query[0] && $interval[1] <= $query[1]) {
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
