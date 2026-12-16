---
id: QuadraticModeSelection
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# QuadraticModeSelection

## Summary

Count candidate frequencies once: O(n*n) strict mode selection can become expected O(n) time with O(n) auxiliary space.

## Detection

One ordinary array parameter. Initialize maximum to integer zero and winner to null. For each candidate scan the same array, count strict identical values starting from zero (the candidate and the scanned value may be compared in either order), and update maximum and winner only when count exceeds maximum. Return winner. Empty input returns null and equal-frequency ties select the earliest input value. Require exact whole-function bodies, distinct ordinary locals, by-value loops without key bindings, ordinary array parameters without defaults or references, and no alternative branches or extra work. Exclude comments, superglobals, ticks declarations, and files containing line-number magic constants. Strict-types declarations are allowed. Source-line changes could otherwise alter observed results in an unrelated function.

## Exceptions (no report)

- E1. Exclude loose comparisons, keyed outputs, altered update or break behavior, reference bindings, extra statements and other unrecognized shapes.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Count candidate frequencies once: O(n*n) strict mode selection can become expected O(n) time with O(n) auxiliary space.`

## Fix

On PHP 8.0 and later offer a risky guarded optimization inserted ahead of the original body. When the array is not empty and holds only integers or only strings, count each value's occurrences with the native counting builtin, then take the first counted value whose frequency equals the greatest one; counts keep first-occurrence order, so this is the same first strict mode. A string list converts the found key back to a string, because numeric string keys become integers. Any other input, including mixed integer and string lists, runs the original algorithm unchanged. Extra memory and eager validation require risky-fix opt-in. Return behavior and native equality semantics remain unchanged.

Expected hash access assumes ordinary average-case table behavior. Encoding and hashing string values cost time proportional to their byte lengths. The estimates count elements and queries rather than string bytes.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function mode(array $values)
{
    $maximum = 0;
    $winner = null;
    <warning descr="Count candidate frequencies once: O(n*n) strict mode selection can become expected O(n) time with O(n) auxiliary space.">foreach ($values as $query) {
        $rank = 0;
        foreach ($values as $value) {
            if ($value === $query) {
                ++$rank;
            }
        }
        if ($rank > $maximum) {
            $maximum = $rank;
            $winner = $query;
        }
    }</warning>

    return $winner;
}
```

```php
<?php

function mode(array $values)
{
    $__custosModeInts = \array_filter($values, '\is_int') === $values;
    if ($values !== [] && ($__custosModeInts || \array_filter($values, '\is_string') === $values)) {
        $__custosModeCounts = \array_count_values($values);
        $__custosModeWinner = \array_search(\max($__custosModeCounts), $__custosModeCounts, true);

        return $__custosModeInts ? $__custosModeWinner : (string) $__custosModeWinner;
    }
    $maximum = 0;
    $winner = null;
    foreach ($values as $query) {
        $rank = 0;
        foreach ($values as $value) {
            if ($value === $query) {
                ++$rank;
            }
        }
        if ($rank > $maximum) {
            $maximum = $rank;
            $winner = $query;
        }
    }

    return $winner;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
