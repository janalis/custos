---
id: RepeatedGroupedDistinctCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedGroupedDistinctCount

## Summary

Index distinct values by group instead of repeatedly scanning rows and match lists: grouped distinct counting can become expected O(n+m) time with O(m) auxiliary space.

## Detection

A function with two ordinary array parameters initializes an empty result, loops over requested keys, initializes an empty unique-value list, scans rows, appends a literal string value field when a literal string grouping field is strictly identical to the requested key and a strict in_array search of that value in the unique list is false, assigns count of the unique list to the result element for the requested key, and returns the result. Both loops are by value without key binding. Each body contains only those statements and the condition has no alternative branch. Input collections, key, row, unique list and result are distinct variables. Builtin calls use ordinary positional arguments and literal true strictness. Both appearances of the value field have identical literal spelling. Exclude default, reference and variadic parameters, comments, ticks and superglobals. Strict-types declarations are allowed. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

- E1. Exclude loose comparisons, computed fields, different uniqueness predicates, different output forms, references, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index distinct values by group: repeated row and membership scans can become expected O(n+m) time with O(m) auxiliary space; preserve strict values and zero counts.`

The dimensions n and m count requested keys and rows. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

None. Scan the rows once into nested sets keyed by group and then by value, and assign each requested group the size of its set, or zero when it has none, for expected O(n+m) time and O(m) extra memory. Array keys only stand in for strict comparison when every group and value is an integer or a string, and the keys need a type prefix so that 1 and "1" stay distinct. Validating the rows at runtime and keeping the original loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function distinctCodes(array $keys, array $rows)
{
    $result = [];
    <warning descr="Index distinct values by group: repeated row and membership scans can become expected O(n+m) time with O(m) auxiliary space; preserve strict values and zero counts.">foreach ($keys as $key) {
        $unique = [];
        foreach ($rows as $row) {
            if ($row['category'] === $key && !in_array($row['code'], $unique, true)) {
                $unique[] = $row['code'];
            }
        }
        $result[$key] = count($unique);
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
