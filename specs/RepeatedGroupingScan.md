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

Exclude loose comparison, alternative branches, additional statements, output replacement, reference iteration, computed fields and unrecognized algorithms. Nested loops alone do not establish an optimization opportunity.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Group rows once: O(n*m) scanning becomes expected O(n+m+k) with O(m) auxiliary space; preserve repeated requested keys and row order.`

The symbols n and m describe requested key and row counts; k counts appended output rows. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

Offer a risky whole-function quick-fix using private local names. Validate ordinary arrays, integer or string requested keys and rows whose fields are scalar or null and whose grouping field is an integer or string. Build type-prefixed buckets preserving strict identity, then append each matching bucket in requested-key order using normal PHP output-key coercion. Repeated requested keys append their rows repeatedly, and no match creates no output element. Preserve row order and all duplicate rows. For unsupported input, release every generated temporary before executing the original body. Extra memory and eager validation require explicit risky-fix opt-in. Use syntax available in PHP 5.3.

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

Native custos rule; no upstream counterpart or conformance requirement.
