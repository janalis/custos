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

Exclude loose equality, additional work, alternative branches, computed fields, reference operations, appending results and unrecognized counting algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Count rows once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; retain zero counts and native result keys.`

The dimensions n and m describe requested keys and row count. Hash lookup uses expected unit-cost access, with additional hashing work proportional to string-key length.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite. Validate ordinary arrays, integer or string keys, and rows with scalar or null fields and an integer or string grouping field. Reject references in the outer arrays and row fields. Build type-prefixed frequency buckets preserving strict identity, then assign a count for every requested key. Missing keys receive zero. Repeated requested keys overwrite earlier counts using PHP's original output-key coercion and insertion order, including integer and numeric-string collisions. Release every generated temporary before executing the original function body for unsupported inputs. Eager validation and additional memory require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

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

```php
<?php

function categoryCounts(array $keys, array $rows)
{
    if (!\is_array($keys) || !\is_array($rows)) {
        unset(
            $__custosCountingBuckets,
            $__custosCountingKey,
            $__custosCountingRow,
            $__custosCountingField,
            $__custosCountingIndex,
            $__custosCountingResult,
            $__custosCountingPosition,
            $__custosCountingFieldKey
        );
        $counts = [];
        foreach ($keys as $key) {
            $count = 0;
            foreach ($rows as $row) {
                if ($row['category'] === $key) {
                    ++$count;
                }
            }
            $counts[$key] = $count;
        }

        return $counts;
    }
    foreach ($keys as $__custosCountingPosition => $__custosCountingKey) {
        if (
            (!\is_int($__custosCountingKey) && !\is_string($__custosCountingKey))
            || \ReflectionReference::fromArrayElement($keys, $__custosCountingPosition) !== null
        ) {
            unset(
                $__custosCountingBuckets,
                $__custosCountingKey,
                $__custosCountingRow,
                $__custosCountingField,
                $__custosCountingIndex,
                $__custosCountingResult,
                $__custosCountingPosition,
                $__custosCountingFieldKey
            );
            $counts = [];
            foreach ($keys as $key) {
                $count = 0;
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        ++$count;
                    }
                }
                $counts[$key] = $count;
            }

            return $counts;
        }
    }
    $__custosCountingBuckets = array();
    foreach ($rows as $__custosCountingPosition => $__custosCountingRow) {
        if (
            \ReflectionReference::fromArrayElement($rows, $__custosCountingPosition) !== null
            || !\is_array($__custosCountingRow)
            || !\array_key_exists('category', $__custosCountingRow)
            || (!\is_int($__custosCountingRow['category']) && !\is_string($__custosCountingRow['category']))
        ) {
            unset(
                $__custosCountingBuckets,
                $__custosCountingKey,
                $__custosCountingRow,
                $__custosCountingField,
                $__custosCountingIndex,
                $__custosCountingResult,
                $__custosCountingPosition,
                $__custosCountingFieldKey
            );
            $counts = [];
            foreach ($keys as $key) {
                $count = 0;
                foreach ($rows as $row) {
                    if ($row['category'] === $key) {
                        ++$count;
                    }
                }
                $counts[$key] = $count;
            }

            return $counts;
        }
        foreach ($__custosCountingRow as $__custosCountingFieldKey => $__custosCountingField) {
            if (
                (!\is_scalar($__custosCountingField) && $__custosCountingField !== null)
                || \ReflectionReference::fromArrayElement($__custosCountingRow, $__custosCountingFieldKey) !== null
            ) {
                unset(
                    $__custosCountingBuckets,
                    $__custosCountingKey,
                    $__custosCountingRow,
                    $__custosCountingField,
                    $__custosCountingIndex,
                    $__custosCountingResult,
                    $__custosCountingPosition,
                    $__custosCountingFieldKey
                );
                $counts = [];
                foreach ($keys as $key) {
                    $count = 0;
                    foreach ($rows as $row) {
                        if ($row['category'] === $key) {
                            ++$count;
                        }
                    }
                    $counts[$key] = $count;
                }

                return $counts;
            }
        }
        $__custosCountingIndex = (\is_int(
            $__custosCountingRow['category']
        ) ? 'i:' : 's:').$__custosCountingRow['category'];
        $__custosCountingBuckets[$__custosCountingIndex] = isset(
            $__custosCountingBuckets[$__custosCountingIndex]
        ) ? $__custosCountingBuckets[$__custosCountingIndex] + 1 : 1;
    }
    $__custosCountingResult = array();
    foreach ($keys as $__custosCountingKey) {
        $__custosCountingIndex = (\is_int($__custosCountingKey) ? 'i:' : 's:').$__custosCountingKey;
        $__custosCountingResult[$__custosCountingKey] = isset(
            $__custosCountingBuckets[$__custosCountingIndex]
        ) ? $__custosCountingBuckets[$__custosCountingIndex] : 0;
    }

    return $__custosCountingResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
