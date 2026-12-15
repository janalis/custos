---
id: RepeatedIntervalSum
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedIntervalSum

## Summary

Sort values once and use prefix sums with binary searches instead of scanning them for every inclusive value interval.

## Detection

A named function with ordinary, nonreference array parameters for values and queries has exactly three statements: initialize a distinct local output to an empty array, iterate queries by value without a key variable, and return the output. Each query iteration initializes a distinct local sum to integer zero, iterates values by value without a key variable, then appends the sum. The inner body only adds the current value with += when value >= query[0] && value <= query[1]. The condition, integer field keys and statement order are exact; there are no alternative branches. Values, queries, output, current query, sum and current value names differ and are not superglobals. The function does not return by reference, use variadic or default parameters, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Reference or keyed iteration, alternate predicates or bounds, nonzero initial sums, alternate accumulation expressions, different append or return values and additional observable work are excluded.
- E2. Arbitrary numeric coercions and overflowing sums are not assumed equivalent to checked integer prefix sums.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Sort once for interval sums: repeated scans can become expected O((n+q)*log(n)) time.`

Here n is the value count and q is the query count. The sorted approach uses O(n) auxiliary storage for sorted values and prefix sums; returned query results are output rather than auxiliary storage.

## Fix

No quick-fix.

When the values are nonnegative integers whose total fits in an integer and each query is a plain pair of integer bounds, the values can be sorted once into a prefix-sum table, and each interval sum is the difference of two prefix sums found by binary search; this costs O((n+q)*log(n)) time and O(n) extra storage. Other inputs, references or possible overflow need the original scan, so a hand-written version must validate first and fall back. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function intervalSums(array $values, array $queries)
{
    $result = [];
    <warning descr="Sort once for interval sums: repeated scans can become expected O((n+q)*log(n)) time.">foreach ($queries as $query) {
        $sum = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
