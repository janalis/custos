---
id: RepeatedIntervalCount
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedIntervalCount

## Summary

Sort integer values once instead of scanning the entire input for every inclusive interval. Two binary searches can replace O(n*q) repeated scans with O((n+q) log n) time and O(n) auxiliary space, excluding output.

## Detection

The complete function has an ordinary values-array parameter followed by an ordinary queries-array parameter, with no references, defaults or variadics. Its only statements initialize a separate result array to empty, traverse queries by value with a plain query variable and no key binding, and return the result.

For every query, initialize a separate counter to decimal integer zero, traverse values by value with a plain value variable and no key binding, then append the counter to the result. The inner loop's only statement increments the counter by one when the value is greater than or equal to query index zero and less than or equal to query index one, using short-circuit conjunction in that order. No else or elseif branches are allowed.

All six variable roles are distinct ordinary cells, not superglobals or the reserved this variable. Array offsets use ordinary square brackets. The function does not return by reference.

## Exceptions (no report)

- E1. Other bodies, changed inputs, reference iteration, shared variable roles, different comparison operators, endpoint indexes, boolean operators or additional effects are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire outer foreach loop.
- Severity: warning.
- Message: `Sort once for interval counts: O(n*q) repeated scans can become O((n+q) log n) time with O(n) auxiliary space.`

Here n is the values-array cardinality and q is the query count. Integer comparisons have constant modeled cost.

## Fix

No quick-fix.

When every value is a plain integer, the values can be copied into a list and sorted once; each inclusive interval is then answered by two binary searches, the first position not below the lower endpoint and the first position above the upper endpoint, whose difference is the count. Duplicates and reversed intervals (count zero) must keep their original results, and inputs with non-integer values, malformed queries or referenced cells still need the original scan. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function interval_counts(array $values, array $queries)
{
    $result = [];
    <warning descr="Sort once for interval counts: O(n*q) repeated scans can become O((n+q) log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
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
