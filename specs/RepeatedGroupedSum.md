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

- E1. Exclude loose comparisons, computed fields, appending output, different accumulation operations, reference iteration, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Sum rows into groups once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; retain zero totals and native result keys.`

The dimensions n and m count requested keys and rows. Hash access uses expected unit-cost indexing; hashing string keys also depends on their length.

## Fix

None. When the requested keys and grouping values are integers or strings and the amounts are nonnegative integers, held without references, scan the rows once to accumulate totals in a hash map keyed by a type-tagged group value (so strict identity is kept), then emit each requested key's total, or zero when it has no rows. This takes expected O(n+m) time and O(m) extra memory. The rewrite is left to the developer because a safe automatic version would have to validate keys, rows and fields, guard against overflow and keep the original loops as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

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

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
