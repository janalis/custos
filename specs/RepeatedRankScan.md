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

Exclude less-than-or-equal comparisons, reversed operands, distinct-value ranks, keyed output, references, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Sort once and binary-search ranks: O(n*q) counting can become O(n*log(n)+q*log(n)) with O(n) auxiliary space; count every strictly smaller value.`

The dimensions n and q count values and queries.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite for nonreferenced integer elements in both arrays. Use the indexed path only with at least two values and at least as many queries as values; otherwise execute the original algorithm. Normalize and sort a private value list once. Use a lower-bound binary search for every query so duplicate values count separately, equal values do not count, and query order and duplicates are preserved. Return a fresh sequential output list with its pointer at the first element. Release all generated temporaries before fallback. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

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

```php
<?php

function ranks(array $values, array $queries)
{
    $__custosRankCount = \count($values);
    if ($__custosRankCount < 2 || \count($queries) < $__custosRankCount) {
        unset(
            $__custosRankSorted,
            $__custosRankValue,
            $__custosRankQuery,
            $__custosRankKey,
            $__custosRankCount,
            $__custosRankLeft,
            $__custosRankRight,
            $__custosRankMid,
            $__custosRankResult
        );
        $result = [];
        foreach ($queries as $query) {
            $rank = 0;
            foreach ($values as $value) {
                if ($value < $query) {
                    ++$rank;
                }
            }
            $result[] = $rank;
        }

        return $result;
    }
    foreach ($values as $__custosRankKey => $__custosRankValue) {
        if (
            !\is_int($__custosRankValue)
            || \ReflectionReference::fromArrayElement($values, $__custosRankKey) !== null
        ) {
            unset(
                $__custosRankSorted,
                $__custosRankValue,
                $__custosRankQuery,
                $__custosRankKey,
                $__custosRankCount,
                $__custosRankLeft,
                $__custosRankRight,
                $__custosRankMid,
                $__custosRankResult
            );
            $result = [];
            foreach ($queries as $query) {
                $rank = 0;
                foreach ($values as $value) {
                    if ($value < $query) {
                        ++$rank;
                    }
                }
                $result[] = $rank;
            }

            return $result;
        }
    }
    foreach ($queries as $__custosRankKey => $__custosRankQuery) {
        if (
            !\is_int($__custosRankQuery)
            || \ReflectionReference::fromArrayElement($queries, $__custosRankKey) !== null
        ) {
            unset(
                $__custosRankSorted,
                $__custosRankValue,
                $__custosRankQuery,
                $__custosRankKey,
                $__custosRankCount,
                $__custosRankLeft,
                $__custosRankRight,
                $__custosRankMid,
                $__custosRankResult
            );
            $result = [];
            foreach ($queries as $query) {
                $rank = 0;
                foreach ($values as $value) {
                    if ($value < $query) {
                        ++$rank;
                    }
                }
                $result[] = $rank;
            }

            return $result;
        }
    }
    $__custosRankSorted = \array_values($values);
    \sort($__custosRankSorted, \SORT_REGULAR);
    $__custosRankResult = array();
    foreach ($queries as $__custosRankQuery) {
        $__custosRankLeft = 0;
        $__custosRankRight = $__custosRankCount;
        while ($__custosRankLeft < $__custosRankRight) {
            $__custosRankMid = $__custosRankLeft + \intdiv($__custosRankRight - $__custosRankLeft, 2);
            if ($__custosRankSorted[$__custosRankMid] < $__custosRankQuery) {
                $__custosRankLeft = $__custosRankMid + 1;
            } else {
                $__custosRankRight = $__custosRankMid;
            }
        }
        $__custosRankResult[] = $__custosRankLeft;
    }

    return $__custosRankResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
