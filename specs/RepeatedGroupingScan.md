---
id: RepeatedGroupingScan
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedGroupingScan

## Summary

Group rows once instead of scanning them for every requested key: O(n*m) scanning becomes expected O(n+m+k) with O(m) auxiliary space and k appended rows.

## Detection

A function takes exactly two ordinary parameters: requested keys and rows. Its body initializes a separate empty output array, loops over requested keys and then rows, appends each row to the output element for the requested key when a literal string field of that row is strictly identical to the requested key, and returns the output array. Each loop has exactly that body and no key or reference binding. All collection, key, row and result variables are distinct. Parameters have no reference, variadic or default behavior. Comments, ticks and superglobals exclude the function. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

- E1. Exclude loose comparison, alternative branches, additional statements, output replacement, reference iteration, computed fields and unrecognized algorithms.
- E2. Nested loops alone do not establish an optimization opportunity.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Group rows once: O(n*m) scanning becomes expected O(n+m+k) with O(m) auxiliary space; preserve repeated requested keys and row order.`

The symbols n and m describe requested key and row counts; k counts appended output rows. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

None.

When the requested keys are integers or strings and every row is an array whose grouping field is an integer or string, one pass over the rows can place them into buckets keyed by type and value, and a second pass over the requested keys can copy each matching bucket into the result. That runs in expected linear time with one extra array of buckets, and it must keep repeated requested keys, row order and strict identity between integers and numeric strings. Other inputs still need the nested scan. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function selectedGroups(array $keys, array $rows)
{
    $groups = [];
    <warning descr="Group rows once: O(n*m) scanning becomes expected O(n+m+k) with O(m) auxiliary space; preserve repeated requested keys and row order.">foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($row['category'] === $key) {
                $groups[$key][] = $row;
            }
        }
    }</warning>

    return $groups;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
