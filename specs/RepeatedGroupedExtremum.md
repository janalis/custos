---
id: RepeatedGroupedExtremum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedGroupedExtremum

## Summary

Find extrema by group once instead of rescanning rows for every requested key: O(n*m) grouped minimum or maximum selection becomes expected O(n+m) with O(m) auxiliary space.

## Detection

A function with two ordinary array parameters initializes an empty result, loops over requested keys, initializes an empty match list, scans rows, appends a literal string amount field when a literal string grouping field is strictly identical to the requested key, assigns min or max of the match list to the result element for that key, and returns the result. Both iterations are by value without key binding. Each body contains only the recognized statements and the comparison has no alternative branch. Collections, key, row, matches and result are distinct variables. The extremum call resolves to the builtin with one ordinary positional argument. Exclude default, variadic and reference parameters, comments, ticks and superglobals. Strict-types declarations are allowed. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

- E1. Exclude loose comparisons, computed fields, different output forms, alternative aggregation, references, extra statements and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Find extrema by group once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; preserve strict groups and empty-match exceptions.`

The dimensions n and m count requested keys and rows. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

None.

When the requested keys are integers or strings and every row is an array with an integer or string group value and an integer amount, one pass over the rows can keep the smallest or largest amount per group in an array keyed by type and value, and a second pass over the requested keys reads each result in expected linear time. A requested group with no matching row must still raise the same error as the original, so a hand-written version has to detect that case and fall back, as it must for other value types and references. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function categoryMinimums(array $keys, array $rows)
{
    $result = [];
    <warning descr="Find extrema by group once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; preserve strict groups and empty-match exceptions.">foreach ($keys as $key) {
        $matches = [];
        foreach ($rows as $row) {
            if ($row['category'] === $key) {
                $matches[] = $row['amount'];
            }
        }
        $result[$key] = min($matches);
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
