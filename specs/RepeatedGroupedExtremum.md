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

```php
<?php

function categoryMinimums(array $keys, array $rows)
{
    if (!\is_array($keys) || !\is_array($rows)) {
        unset(
            $__custosGroupedExtremumBuckets,
            $__custosGroupedExtremumKey,
            $__custosGroupedExtremumRow,
            $__custosGroupedExtremumField,
            $__custosGroupedExtremumIndex,
            $__custosGroupedExtremumResult,
            $__custosGroupedExtremumPosition,
            $__custosGroupedExtremumFieldKey,
            $__custosGroupedExtremumAmount
        );
        $result = [];
        foreach ($keys as $key) {
            $matches = [];
            foreach ($rows as $row) {
                if ($row['category'] === $key) {
                    $matches[] = $row['amount'];
                }
            }
            $result[$key] = min($matches);
        }

        return $result;
    }
    foreach ($keys as $__custosGroupedExtremumPosition => $__custosGroupedExtremumKey) {
        if (
            (!\is_int($__custosGroupedExtremumKey) && !\is_string($__custosGroupedExtremumKey))
            || \ReflectionReference::fromArrayElement($keys, $__custosGroupedExtremumPosition) !== null
        ) {
            unset(
                $__custosGroupedExtremumBuckets,
                $__custosGroupedExtremumKey,
                $__custosGroupedExtremumRow,
                $__custosGroupedExtremumField,
                $__custosGroupedExtremumIndex,
                $__custosGroupedExtremumResult,
                $__custosGroupedExtremumPosition,
                $__custosGroupedExtremumFieldKey,
                $__custosGroupedExtremumAmount
            );
            $result = [];
            foreach ($keys as $key) {
                $matches = [];
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        $matches[] = $row['amount'];
                    }
                }
                $result[$key] = min($matches);
            }

            return $result;
        }
    }
    $__custosGroupedExtremumBuckets = array();
    foreach ($rows as $__custosGroupedExtremumPosition => $__custosGroupedExtremumRow) {
        if (
            \ReflectionReference::fromArrayElement($rows, $__custosGroupedExtremumPosition) !== null
            || !\is_array($__custosGroupedExtremumRow)
            || !\array_key_exists('category', $__custosGroupedExtremumRow)
            || !\array_key_exists('amount', $__custosGroupedExtremumRow)
            || (!\is_int(
                $__custosGroupedExtremumRow['category']
            ) && !\is_string($__custosGroupedExtremumRow['category']))
        ) {
            unset(
                $__custosGroupedExtremumBuckets,
                $__custosGroupedExtremumKey,
                $__custosGroupedExtremumRow,
                $__custosGroupedExtremumField,
                $__custosGroupedExtremumIndex,
                $__custosGroupedExtremumResult,
                $__custosGroupedExtremumPosition,
                $__custosGroupedExtremumFieldKey,
                $__custosGroupedExtremumAmount
            );
            $result = [];
            foreach ($keys as $key) {
                $matches = [];
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        $matches[] = $row['amount'];
                    }
                }
                $result[$key] = min($matches);
            }

            return $result;
        }
        foreach ($__custosGroupedExtremumRow as $__custosGroupedExtremumFieldKey => $__custosGroupedExtremumField) {
            if (
                (!\is_scalar($__custosGroupedExtremumField) && $__custosGroupedExtremumField !== null)
                || \ReflectionReference::fromArrayElement(
                    $__custosGroupedExtremumRow,
                    $__custosGroupedExtremumFieldKey
                ) !== null
            ) {
                unset(
                    $__custosGroupedExtremumBuckets,
                    $__custosGroupedExtremumKey,
                    $__custosGroupedExtremumRow,
                    $__custosGroupedExtremumField,
                    $__custosGroupedExtremumIndex,
                    $__custosGroupedExtremumResult,
                    $__custosGroupedExtremumPosition,
                    $__custosGroupedExtremumFieldKey,
                    $__custosGroupedExtremumAmount
                );
                $result = [];
                foreach ($keys as $key) {
                    $matches = [];
                    foreach ($rows as $row) {
                        if ($row['category'] === $key) {
                            $matches[] = $row['amount'];
                        }
                    }
                    $result[$key] = min($matches);
                }

                return $result;
            }
        }
        $__custosGroupedExtremumIndex = (\is_int(
            $__custosGroupedExtremumRow['category']
        ) ? 'i:' : 's:').$__custosGroupedExtremumRow['category'];
        $__custosGroupedExtremumAmount = $__custosGroupedExtremumRow['amount'];
        if (!\is_int($__custosGroupedExtremumAmount)) {
            unset(
                $__custosGroupedExtremumBuckets,
                $__custosGroupedExtremumKey,
                $__custosGroupedExtremumRow,
                $__custosGroupedExtremumField,
                $__custosGroupedExtremumIndex,
                $__custosGroupedExtremumResult,
                $__custosGroupedExtremumPosition,
                $__custosGroupedExtremumFieldKey,
                $__custosGroupedExtremumAmount
            );
            $result = [];
            foreach ($keys as $key) {
                $matches = [];
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        $matches[] = $row['amount'];
                    }
                }
                $result[$key] = min($matches);
            }

            return $result;
        }
        if (
            !isset($__custosGroupedExtremumBuckets[$__custosGroupedExtremumIndex])
            || $__custosGroupedExtremumAmount < $__custosGroupedExtremumBuckets[$__custosGroupedExtremumIndex]
        ) {
            $__custosGroupedExtremumBuckets[$__custosGroupedExtremumIndex] = $__custosGroupedExtremumAmount;
        }
    }
    $__custosGroupedExtremumResult = array();
    foreach ($keys as $__custosGroupedExtremumKey) {
        $__custosGroupedExtremumIndex = (\is_int(
            $__custosGroupedExtremumKey
        ) ? 'i:' : 's:').$__custosGroupedExtremumKey;
        if (!isset($__custosGroupedExtremumBuckets[$__custosGroupedExtremumIndex])) {
            unset(
                $__custosGroupedExtremumBuckets,
                $__custosGroupedExtremumKey,
                $__custosGroupedExtremumRow,
                $__custosGroupedExtremumField,
                $__custosGroupedExtremumIndex,
                $__custosGroupedExtremumResult,
                $__custosGroupedExtremumPosition,
                $__custosGroupedExtremumFieldKey,
                $__custosGroupedExtremumAmount
            );
            $result = [];
            foreach ($keys as $key) {
                $matches = [];
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        $matches[] = $row['amount'];
                    }
                }
                $result[$key] = min($matches);
            }

            return $result;
        }
        $__custosGroupedExtremumResult[$__custosGroupedExtremumKey] = $__custosGroupedExtremumBuckets[$__custosGroupedExtremumIndex];
    }

    return $__custosGroupedExtremumResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
