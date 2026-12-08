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

Exclude different bodies, endpoint indexes, comparison or boolean operators, reordered comparisons, reference iteration, shared roles, superglobals, the reserved this variable, and added effects. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete outer query loop.
- Severity: warning.
- Message: `Sort endpoints once for overlap counts: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.`

Here n counts intervals and q counts queries. Integer comparisons have constant modeled cost.

## Fix

From PHP 8.0, offer an explicitly risky whole-body replacement when there are no body comments, ticks, or explicit line-number constants in the file. Preserve the callable declaration, modifiers, parameters, captures, and return type. Use the original body for fewer than two intervals or fewer queries than intervals.

Require every interval and query to be an ordinary two-entry array with exactly indexes zero and one, integer endpoints, and start less than or equal to end. Neither outer elements nor endpoints may be references. Validate all tuples before sorting. Unsupported or reversed tuples execute the original body after releasing generated locals; a reversed query must not become zero because the original condition can still match broad intervals.

Build private lists of starts and ends, sort each once, and answer a query with the number of starts at most its end minus the number of ends strictly below its start. Preserve duplicate multiplicities and touching endpoints. Use static private lower-bound and upper-bound searches with midpoint left plus half the remaining distance. Do not adjust endpoints arithmetically. Integer extremes are supported without overflow.

No global helper is introduced. Private names do not collide with original locals or captures. Fallback retains original short-circuit evaluation, warnings, errors, coercions, and object destruction order. Additional storage and changed validation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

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

Native custos rule; no upstream counterpart or conformance requirement.
