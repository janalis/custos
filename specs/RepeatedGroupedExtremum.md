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

Exclude loose comparisons, computed fields, different output forms, alternative aggregation, references, extra statements and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Find extrema by group once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; preserve strict groups and empty-match exceptions.`

The dimensions n and m count requested keys and rows. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite. Accept nonreferenced integer or string requested keys and rows whose fields are nonreferenced scalar or null values. Both named fields must exist; grouping values must be integers or strings and amounts must be integers, including negative values and platform extremes. Build type-prefixed buckets to preserve strict grouping identity and retain one minimum or maximum per group. Preserve requested-key order, repeated-key overwrites, native output-key coercion and the output pointer at the first entry. If any requested group has no matching rows, execute the original body so the original empty-match exception is retained. Release all generated temporaries before every fallback for missing groups or unsupported inputs. Eager validation and extra memory require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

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

Native custos rule; no upstream counterpart or conformance requirement.
