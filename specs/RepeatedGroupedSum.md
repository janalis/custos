---
id: RepeatedGroupedSum
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedGroupedSum

## Summary

Sum rows into groups once instead of rescanning them for every requested key: O(n*m) repeated grouped summation becomes expected O(n+m) with O(m) auxiliary space.

## Detection

A function with two ordinary array parameters initializes an empty result, loops over requested keys, initializes a local integer total to zero, scans rows, adds a literal string amount field when a literal string grouping field is strictly identical to the requested key, assigns the total to the result element for that key, and returns the result. Both iterations are by value without key binding. Each body contains only those statements, and the comparison has no alternative branch. Collections, key, row, total and result variables are distinct. Exclude reference, default or variadic parameters, comments, ticks and superglobals. Strict-types declarations are allowed. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

Exclude loose comparisons, computed fields, appending output, different accumulation operations, reference iteration, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Sum rows into groups once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; retain zero totals and native result keys.`

The dimensions n and m count requested keys and rows. Hash access uses expected unit-cost indexing; hashing string keys also depends on their length.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite. Accept ordinary arrays with nonreferenced integer or string keys, and nonreferenced rows whose fields are nonreferenced scalar or null values. Both named fields must exist; grouping values must be integers or strings and amounts must be nonnegative integers. Type-prefixed buckets preserve strict grouping identity. Check every bucket addition against the platform integer maximum, falling back before overflow. Emit a result for every requested key, assigning zero for absent groups. Preserve requested-key order, repeated-key overwrites, numeric-string output-key coercion, and the output pointer at the first entry. Release all generated temporaries before executing the original body for unsupported types, fields, references or overflow. Eager validation and extra memory require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function categoryTotals(array $keys, array $rows)
{
    $totals = [];
    <warning descr="Sum rows into groups once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; retain zero totals and native result keys.">foreach ($keys as $key) {
        $total = 0;
        foreach ($rows as $row) {
            if ($row['category'] === $key) {
                $total += $row['amount'];
            }
        }
        $totals[$key] = $total;
    }</warning>

    return $totals;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
