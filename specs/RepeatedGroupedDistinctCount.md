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

Exclude loose comparisons, computed fields, different uniqueness predicates, different output forms, references, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index distinct values by group: repeated row and membership scans can become expected O(n+m) time with O(m) auxiliary space; preserve strict values and zero counts.`

The dimensions n and m count requested keys and rows. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite. Accept nonreferenced integer or string requested keys and rows with nonreferenced scalar or null fields. Both named fields must exist and their values must be integers or strings. Use type-prefixed nested sets to preserve strict grouping and value identity, including integer versus numeric-string distinctions. Assign each requested group its distinct count, with zero for absent groups. Preserve requested-key order, repeated-key overwrites, native output-key coercion and the output pointer at the first entry. Release all generated temporaries before executing the original body for unsupported fields, types or references. Eager validation and extra memory require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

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

```php
<?php

function distinctCodes(array $keys, array $rows)
{
    if (!\is_array($keys) || !\is_array($rows)) {
        unset(
            $__custosGroupedDistinctSets,
            $__custosGroupedDistinctKey,
            $__custosGroupedDistinctRow,
            $__custosGroupedDistinctField,
            $__custosGroupedDistinctIndex,
            $__custosGroupedDistinctResult,
            $__custosGroupedDistinctPosition,
            $__custosGroupedDistinctFieldKey,
            $__custosGroupedDistinctValueHash
        );
        $result = [];
        foreach ($keys as $key) {
            $unique = [];
            foreach ($rows as $row) {
                if ($row['category'] === $key && !in_array($row['code'], $unique, true)) {
                    $unique[] = $row['code'];
                }
            }
            $result[$key] = count($unique);
        }

        return $result;
    }
    foreach ($keys as $__custosGroupedDistinctPosition => $__custosGroupedDistinctKey) {
        if (
            (!\is_int($__custosGroupedDistinctKey) && !\is_string($__custosGroupedDistinctKey))
            || \ReflectionReference::fromArrayElement($keys, $__custosGroupedDistinctPosition) !== null
        ) {
            unset(
                $__custosGroupedDistinctSets,
                $__custosGroupedDistinctKey,
                $__custosGroupedDistinctRow,
                $__custosGroupedDistinctField,
                $__custosGroupedDistinctIndex,
                $__custosGroupedDistinctResult,
                $__custosGroupedDistinctPosition,
                $__custosGroupedDistinctFieldKey,
                $__custosGroupedDistinctValueHash
            );
            $result = [];
            foreach ($keys as $key) {
                $unique = [];
                foreach ($rows as $row) {
                    if ($row['category'] === $key && !in_array($row['code'], $unique, true)) {
                        $unique[] = $row['code'];
                    }
                }
                $result[$key] = count($unique);
            }

            return $result;
        }
    }
    $__custosGroupedDistinctSets = array();
    foreach ($rows as $__custosGroupedDistinctPosition => $__custosGroupedDistinctRow) {
        if (
            \ReflectionReference::fromArrayElement($rows, $__custosGroupedDistinctPosition) !== null
            || !\is_array($__custosGroupedDistinctRow)
            || !\array_key_exists('category', $__custosGroupedDistinctRow)
            || !\array_key_exists('code', $__custosGroupedDistinctRow)
            || (!\is_int(
                $__custosGroupedDistinctRow['category']
            ) && !\is_string($__custosGroupedDistinctRow['category']))
            || (!\is_int($__custosGroupedDistinctRow['code']) && !\is_string($__custosGroupedDistinctRow['code']))
        ) {
            unset(
                $__custosGroupedDistinctSets,
                $__custosGroupedDistinctKey,
                $__custosGroupedDistinctRow,
                $__custosGroupedDistinctField,
                $__custosGroupedDistinctIndex,
                $__custosGroupedDistinctResult,
                $__custosGroupedDistinctPosition,
                $__custosGroupedDistinctFieldKey,
                $__custosGroupedDistinctValueHash
            );
            $result = [];
            foreach ($keys as $key) {
                $unique = [];
                foreach ($rows as $row) {
                    if ($row['category'] === $key && !in_array($row['code'], $unique, true)) {
                        $unique[] = $row['code'];
                    }
                }
                $result[$key] = count($unique);
            }

            return $result;
        }
        foreach ($__custosGroupedDistinctRow as $__custosGroupedDistinctFieldKey => $__custosGroupedDistinctField) {
            if (
                (!\is_scalar($__custosGroupedDistinctField) && $__custosGroupedDistinctField !== null)
                || \ReflectionReference::fromArrayElement(
                    $__custosGroupedDistinctRow,
                    $__custosGroupedDistinctFieldKey
                ) !== null
            ) {
                unset(
                    $__custosGroupedDistinctSets,
                    $__custosGroupedDistinctKey,
                    $__custosGroupedDistinctRow,
                    $__custosGroupedDistinctField,
                    $__custosGroupedDistinctIndex,
                    $__custosGroupedDistinctResult,
                    $__custosGroupedDistinctPosition,
                    $__custosGroupedDistinctFieldKey,
                    $__custosGroupedDistinctValueHash
                );
                $result = [];
                foreach ($keys as $key) {
                    $unique = [];
                    foreach ($rows as $row) {
                        if ($row['category'] === $key && !in_array($row['code'], $unique, true)) {
                            $unique[] = $row['code'];
                        }
                    }
                    $result[$key] = count($unique);
                }

                return $result;
            }
        }
        $__custosGroupedDistinctIndex = (\is_int(
            $__custosGroupedDistinctRow['category']
        ) ? 'i:' : 's:').$__custosGroupedDistinctRow['category'];
        $__custosGroupedDistinctValueHash = (\is_int(
            $__custosGroupedDistinctRow['code']
        ) ? 'i:' : 's:').$__custosGroupedDistinctRow['code'];
        $__custosGroupedDistinctSets[$__custosGroupedDistinctIndex][$__custosGroupedDistinctValueHash] = true;
    }
    $__custosGroupedDistinctResult = array();
    foreach ($keys as $__custosGroupedDistinctKey) {
        $__custosGroupedDistinctIndex = (\is_int(
            $__custosGroupedDistinctKey
        ) ? 'i:' : 's:').$__custosGroupedDistinctKey;
        $__custosGroupedDistinctResult[$__custosGroupedDistinctKey] = isset(
            $__custosGroupedDistinctSets[$__custosGroupedDistinctIndex]
        ) ? \count($__custosGroupedDistinctSets[$__custosGroupedDistinctIndex]) : 0;
    }

    return $__custosGroupedDistinctResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
