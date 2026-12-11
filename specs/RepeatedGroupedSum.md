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

```php
<?php

function categoryTotals(array $keys, array $rows)
{
    if (!\is_array($keys) || !\is_array($rows)) {
        unset(
            $__custosGroupedSumBuckets,
            $__custosGroupedSumKey,
            $__custosGroupedSumRow,
            $__custosGroupedSumField,
            $__custosGroupedSumIndex,
            $__custosGroupedSumResult,
            $__custosGroupedSumPosition,
            $__custosGroupedSumFieldKey,
            $__custosGroupedSumAmount,
            $__custosGroupedSumTotal
        );
        $totals = [];
        foreach ($keys as $key) {
            $total = 0;
            foreach ($rows as $row) {
                if ($row['category'] === $key) {
                    $total += $row['amount'];
                }
            }
            $totals[$key] = $total;
        }

        return $totals;
    }
    foreach ($keys as $__custosGroupedSumPosition => $__custosGroupedSumKey) {
        if (
            (!\is_int($__custosGroupedSumKey) && !\is_string($__custosGroupedSumKey))
            || \ReflectionReference::fromArrayElement($keys, $__custosGroupedSumPosition) !== null
        ) {
            unset(
                $__custosGroupedSumBuckets,
                $__custosGroupedSumKey,
                $__custosGroupedSumRow,
                $__custosGroupedSumField,
                $__custosGroupedSumIndex,
                $__custosGroupedSumResult,
                $__custosGroupedSumPosition,
                $__custosGroupedSumFieldKey,
                $__custosGroupedSumAmount,
                $__custosGroupedSumTotal
            );
            $totals = [];
            foreach ($keys as $key) {
                $total = 0;
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        $total += $row['amount'];
                    }
                }
                $totals[$key] = $total;
            }

            return $totals;
        }
    }
    $__custosGroupedSumBuckets = array();
    foreach ($rows as $__custosGroupedSumPosition => $__custosGroupedSumRow) {
        if (
            \ReflectionReference::fromArrayElement($rows, $__custosGroupedSumPosition) !== null
            || !\is_array($__custosGroupedSumRow)
            || !\array_key_exists('category', $__custosGroupedSumRow)
            || !\array_key_exists('amount', $__custosGroupedSumRow)
            || (!\is_int($__custosGroupedSumRow['category']) && !\is_string($__custosGroupedSumRow['category']))
        ) {
            unset(
                $__custosGroupedSumBuckets,
                $__custosGroupedSumKey,
                $__custosGroupedSumRow,
                $__custosGroupedSumField,
                $__custosGroupedSumIndex,
                $__custosGroupedSumResult,
                $__custosGroupedSumPosition,
                $__custosGroupedSumFieldKey,
                $__custosGroupedSumAmount,
                $__custosGroupedSumTotal
            );
            $totals = [];
            foreach ($keys as $key) {
                $total = 0;
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        $total += $row['amount'];
                    }
                }
                $totals[$key] = $total;
            }

            return $totals;
        }
        foreach ($__custosGroupedSumRow as $__custosGroupedSumFieldKey => $__custosGroupedSumField) {
            if (
                (!\is_scalar($__custosGroupedSumField) && $__custosGroupedSumField !== null)
                || \ReflectionReference::fromArrayElement($__custosGroupedSumRow, $__custosGroupedSumFieldKey) !== null
            ) {
                unset(
                    $__custosGroupedSumBuckets,
                    $__custosGroupedSumKey,
                    $__custosGroupedSumRow,
                    $__custosGroupedSumField,
                    $__custosGroupedSumIndex,
                    $__custosGroupedSumResult,
                    $__custosGroupedSumPosition,
                    $__custosGroupedSumFieldKey,
                    $__custosGroupedSumAmount,
                    $__custosGroupedSumTotal
                );
                $totals = [];
                foreach ($keys as $key) {
                    $total = 0;
                    foreach ($rows as $row) {
                        if ($row['category'] === $key) {
                            $total += $row['amount'];
                        }
                    }
                    $totals[$key] = $total;
                }

                return $totals;
            }
        }
        $__custosGroupedSumIndex = (\is_int(
            $__custosGroupedSumRow['category']
        ) ? 'i:' : 's:').$__custosGroupedSumRow['category'];
        $__custosGroupedSumAmount = $__custosGroupedSumRow['amount'];
        $__custosGroupedSumTotal = isset(
            $__custosGroupedSumBuckets[$__custosGroupedSumIndex]
        ) ? $__custosGroupedSumBuckets[$__custosGroupedSumIndex] : 0;
        if (
            !\is_int($__custosGroupedSumAmount)
            || $__custosGroupedSumAmount < 0
            || $__custosGroupedSumAmount > \PHP_INT_MAX - $__custosGroupedSumTotal
        ) {
            unset(
                $__custosGroupedSumBuckets,
                $__custosGroupedSumKey,
                $__custosGroupedSumRow,
                $__custosGroupedSumField,
                $__custosGroupedSumIndex,
                $__custosGroupedSumResult,
                $__custosGroupedSumPosition,
                $__custosGroupedSumFieldKey,
                $__custosGroupedSumAmount,
                $__custosGroupedSumTotal
            );
            $totals = [];
            foreach ($keys as $key) {
                $total = 0;
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        $total += $row['amount'];
                    }
                }
                $totals[$key] = $total;
            }

            return $totals;
        }
        $__custosGroupedSumBuckets[$__custosGroupedSumIndex] = $__custosGroupedSumTotal + $__custosGroupedSumAmount;
    }
    $__custosGroupedSumResult = array();
    foreach ($keys as $__custosGroupedSumKey) {
        $__custosGroupedSumIndex = (\is_int($__custosGroupedSumKey) ? 'i:' : 's:').$__custosGroupedSumKey;
        $__custosGroupedSumResult[$__custosGroupedSumKey] = isset(
            $__custosGroupedSumBuckets[$__custosGroupedSumIndex]
        ) ? $__custosGroupedSumBuckets[$__custosGroupedSumIndex] : 0;
    }

    return $__custosGroupedSumResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
