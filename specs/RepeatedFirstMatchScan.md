---
id: RepeatedFirstMatchScan
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedFirstMatchScan

## Summary

Index the first matching row once instead of scanning all rows for every requested key.

## Detection

A named function with ordinary, nonreference array parameters for requested keys and rows has exactly three statements: initialize a distinct local output to an empty array, iterate requested keys by value without a key variable, and return the output. Each request iteration contains only a by-value, keyless rows loop. The inner body only tests row[group] === requestedKey, where group is an ordinary noninterpolated quoted string literal. On a match it assigns the entire current row to output[requestedKey], then executes a plain break. There are no alternative branches or additional statements. Keys, rows, output, current key and current row names differ and are not superglobals. The function does not return by reference, use variadic or default parameters, contain body comments, or run in a file using ticks. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

- E1. Reference or keyed iteration, loose comparisons, dynamic field names, different assignment keys or row values, nonlocal breaks, alternate returns and observable additional work are excluded.
- E2. The rule does not replace last-match or all-match collection algorithms with first-match lookup.

## Report

- Range: the outer request loop.
- Severity: warning.
- Message: `Index first matching rows: repeated scans can become expected O(n+m) lookups.`

Here n is the request count and m is the row count. Hashing assumes bounded scalar width; string hashing and storage also cost their byte lengths. Validation includes every row field. The index retains at most one row per distinct typed group value.

## Fix

No quick-fix. One pass over the rows can record, for each group value not yet seen, the first row that carries it; a second pass over the requested keys then reads each match from that index, for expected O(n+m) time and memory proportional to the distinct group values. It holds when keys and group values are integers or strings, kept apart by type in the index so that strict comparison is preserved. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

The diagnostic has no version gating.

## Examples

```php
<?php

function firstRows(array $keys, array $rows)
{
    $result = [];
    <warning descr="Index first matching rows: repeated scans can become expected O(n+m) lookups.">foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($row['group'] === $key) {
                $result[$key] = $row;
                break;
            }
        }
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
