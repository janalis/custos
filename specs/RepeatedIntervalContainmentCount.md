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

Exclude different bodies, endpoint indexes, comparison or boolean operators, reordered comparisons, reference iteration, shared roles, superglobals, the reserved this variable, and added effects. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete outer query loop.
- Severity: warning.
- Message: `Sweep sorted endpoints for containment counts: O(n*q) scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.`

Here n counts intervals and q counts queries. Integer comparisons have constant modeled cost.

## Fix

From PHP 8.0, offer an explicitly risky whole-body replacement when there are no body comments, ticks, or explicit line-number constants in the file. Preserve the callable declaration, modifiers, parameters, captures, and return type. Use the original body for fewer than two intervals, fewer queries than intervals, or an interval count below the integer bit length of the query count. The last threshold avoids sorting an enormous query set for a tiny interval set. Reject an interval count at the platform integer maximum before allocating an extra Fenwick slot.

Require every interval and query to be an ordinary two-entry array with exactly indexes zero and one, integer endpoints, and start less than or equal to end. Neither outer elements nor endpoints may be references. Validate all tuples before sorting. Unsupported or reversed tuples execute the original body after releasing generated locals; a reversed query must not become zero because the original condition can still match broad intervals.

Sort a private interval list by descending start, and sort private queries by descending start while retaining each original ordinal. Compress a sorted list of interval ends into distinct integer ranks. For each query, insert every interval whose start is at least the query start into a Fenwick frequency tree, then count inserted ends at most the query end. Restore results to original query order. Duplicate intervals and inclusive endpoints retain their multiplicities.

Use safe binary-search midpoints and integer comparisons without subtracting endpoints. Fenwick updates check the remaining index distance before advancing, and prefix queries descend by low bits. End-rank storage has one extra slot only after verifying that addition fits. Frequency totals never exceed the actual interval cardinality. No endpoint is incremented or decremented, so both platform integer extremes are supported. The sweep introduces no reference cycle or global helper.

No global helper is introduced. Private names do not collide with original locals or captures. Fallback retains original short-circuit evaluation, warnings, errors, coercions, and object destruction order. Additional storage and changed validation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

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

Native custos rule; no upstream counterpart or conformance requirement.
