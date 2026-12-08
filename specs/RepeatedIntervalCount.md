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

Other bodies, changed inputs, reference iteration, shared variable roles, different comparison operators, endpoint indexes, boolean operators or additional effects are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire outer foreach loop.
- Severity: warning.
- Message: `Sort once for interval counts: O(n*q) repeated scans can become O((n+q) log n) time with O(n) auxiliary space.`

Here n is the values-array cardinality and q is the query count. Integer comparisons have constant modeled cost.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. Use the original algorithm for fewer than two values or fewer queries than values. Otherwise require integer values without referenced cells, checking references with the builtin reflection facility. Normalize values without retaining their keys, and sort that private list once.

Each query must be an ordinary array containing exactly indexes zero and one, both integer endpoints. Neither endpoint nor the outer query element may be referenced. A reversed interval returns integer zero. Otherwise subtract the first position greater than or equal to the lower endpoint from the first position strictly greater than the upper endpoint. Retain duplicate multiplicities and inclusive boundaries, including both platform integer extremes.

Use private static local lower-bound and upper-bound searches. Compute each midpoint from the left bound plus half the remaining distance, never by adding the two bounds first. Do not increment or decrement query endpoints to convert inclusivity. No global helper function is introduced. Sorted storage depends only on actual input size.

Malformed queries, unsupported values and referenced cells execute the original body after releasing generated temporaries. Preserve original short-circuit comparisons, warnings, errors, coercions and object destruction order. Generated locals do not collide with the original function. Additional storage and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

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
