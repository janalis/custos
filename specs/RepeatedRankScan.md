---
id: RepeatedRankScan
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedRankScan

## Summary

Sort once and binary-search ranks instead of scanning all values for each query: O(n*q) rank counting can become O(n*log(n)+q*log(n)) with O(n) auxiliary space.

## Detection

A function with two ordinary array parameters initializes an empty output list, iterates over queries, initializes a local integer rank to zero, scans values, increments rank when the value is strictly less than the query, appends rank to the output, and returns the output. Both loops are by value without key binding. Each body contains exactly the recognized statements, and the comparison has no alternative branch. Collections, query, value, rank and result variables are distinct. Exclude default, variadic or reference parameters, comments, ticks and superglobals. Strict-types declarations are allowed.

## Exceptions (no report)

- E1. Exclude less-than-or-equal comparisons, reversed operands, distinct-value ranks, keyed output, references, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Sort once and binary-search ranks: O(n*q) counting can become O(n*log(n)+q*log(n)) with O(n) auxiliary space; count every strictly smaller value.`

The dimensions n and q count values and queries.

## Fix

None. A faster version can be written by hand: sort a copy of the values once, then find each query's rank with a lower-bound binary search, which counts the strictly smaller values in O(log n). This takes O(n*log(n)+q*log(n)) time with O(n) extra memory, but it only matches the original comparisons when both arrays hold plain integers without references. Guarding other inputs automatically would add more code than the loops it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Reporting has no version restriction.

## Examples

```php
<?php

function ranks(array $values, array $queries)
{
    $result = [];
    <warning descr="Sort once and binary-search ranks: O(n*q) counting can become O(n*log(n)+q*log(n)) with O(n) auxiliary space; count every strictly smaller value.">foreach ($queries as $query) {
        $rank = 0;
        foreach ($values as $value) {
            if ($value < $query) {
                ++$rank;
            }
        }
        $result[] = $rank;
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
