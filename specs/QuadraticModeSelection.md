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

Exclude loose comparisons, keyed outputs, altered update or break behavior, reference bindings, extra statements and other unrecognized shapes.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Count candidate frequencies once: O(n*n) strict mode selection can become expected O(n) time with O(n) auxiliary space.`

## Fix

On PHP 8.0 and later offer a risky guarded whole-function optimization. Validate every array cell as a nonreferenced integer or string before indexing. Build type-distinguishing frequency buckets, then traverse the original values in order and update the winner only for a strictly greater frequency. Unsupported values and reference cells execute the original algorithm after generated temporary cleanup. Extra memory and eager validation require risky-fix opt-in. Return behavior and native equality semantics remain unchanged.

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
    foreach ($values as $__custosModeKey => $__custosModeValue) {
        if (
            (!\is_int($__custosModeValue) && !\is_string($__custosModeValue))
            || \ReflectionReference::fromArrayElement($values, $__custosModeKey) !== null
        ) {
            unset(
                $__custosModeCounts,
                $__custosModeValue,
                $__custosModeKey,
                $__custosModeHash,
                $__custosModeMaximum,
                $__custosModeWinner
            );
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
    }
    $__custosModeCounts = array();
    foreach ($values as $__custosModeValue) {
        $__custosModeHash = (\is_int($__custosModeValue) ? 'i:' : 's:').$__custosModeValue;
        $__custosModeCounts[$__custosModeHash] = isset(
            $__custosModeCounts[$__custosModeHash]
        ) ? $__custosModeCounts[$__custosModeHash] + 1 : 1;
    }
    $__custosModeMaximum = 0;
    $__custosModeWinner = null;
    foreach ($values as $__custosModeValue) {
        $__custosModeHash = (\is_int($__custosModeValue) ? 'i:' : 's:').$__custosModeValue;
        if ($__custosModeCounts[$__custosModeHash] > $__custosModeMaximum) {
            $__custosModeMaximum = $__custosModeCounts[$__custosModeHash];
            $__custosModeWinner = $__custosModeValue;
        }
    }

    return $__custosModeWinner;
}
```

## Divergences

Native rule; no upstream counterpart.
