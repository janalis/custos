---
id: RepeatedCountingScan
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedCountingScan

## Summary

Count rows once instead of scanning them for every requested key: O(n*m) repeated counting becomes expected O(n+m) with O(m) auxiliary space.

## Detection

A function with two ordinary parameters initializes an empty result array, loops over requested keys, resets a local counter to integer zero, scans rows, increments the counter exactly once for each row whose literal string field is strictly identical to the requested key, assigns the counter to the result element for that key, and returns the result array. Both loops have by-value variables and no key binding. Every collection, key, row, counter and result variable is distinct. Parameters have no reference, variadic or default behavior. Exclude comments, ticks and superglobals. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

- E1. Exclude loose equality, additional work, alternative branches, computed fields, reference operations, appending results and unrecognized counting algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Count rows once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; retain zero counts and native result keys.`

The dimensions n and m describe requested keys and row count. Hash lookup uses expected unit-cost access, with additional hashing work proportional to string-key length.

## Fix

None. Scan the rows once to build a frequency array keyed by the grouping field, then fill the result by looking up each requested key and defaulting to zero, for expected O(n+m) time and O(m) extra memory. Array keys only stand in for strict comparison when every key and field value is an integer or a string, and the key needs a type prefix so that 1 and "1" stay distinct. Validating the rows at runtime and keeping the original loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function categoryCounts(array $keys, array $rows)
{
    $counts = [];
    <warning descr="Count rows once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; retain zero counts and native result keys.">foreach ($keys as $key) {
        $count = 0;
        foreach ($rows as $row) {
            if ($row['category'] === $key) {
                ++$count;
            }
        }
        $counts[$key] = $count;
    }</warning>

    return $counts;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
