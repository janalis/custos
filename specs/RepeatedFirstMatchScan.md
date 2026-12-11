---
id: RepeatedFirstMatchScan
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedFirstMatchScan

## Summary

Index the first matching row once instead of scanning all rows for every requested key.

## Detection

A named function with ordinary, nonreference array parameters for requested keys and rows has exactly three statements: initialize a distinct local output to an empty array, iterate requested keys by value without a key variable, and return the output. Each request iteration contains only a by-value, keyless rows loop. The inner body only tests row[group] === requestedKey, where group is an ordinary noninterpolated quoted string literal. On a match it assigns the entire current row to output[requestedKey], then executes a plain break. There are no alternative branches or additional statements. Keys, rows, output, current key and current row names differ and are not superglobals. The function does not return by reference, use variadic or default parameters, contain body comments, or run in a file using ticks. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

Reference or keyed iteration, loose comparisons, dynamic field names, different assignment keys or row values, nonlocal breaks, alternate returns and observable additional work are excluded. The rule does not replace last-match or all-match collection algorithms with first-match lookup.

## Report

- Range: the outer request loop.
- Severity: warning.
- Message: `Index first matching rows: repeated scans can become expected O(n+m) lookups.`

Here n is the request count and m is the row count. Hashing assumes bounded scalar width; string hashing and storage also cost their byte lengths. Validation includes every row field. The index retains at most one row per distinct typed group value.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Empty requested keys return an empty result without inspecting rows. Otherwise require every requested key and every row group value to be an integer or string, with no referenced cells. Rows must be unreferenced arrays containing the group field, and every field must be scalar or null with no references.

Index only the first row for each group value using distinct integer and string key prefixes. Iterate requests in original order, omitting missing matches. Assign matches using the original native output key rather than a typed index key: this preserves numeric-string key coercion, later requested-key overwrites, original insertion order and repeated requests. Unsupported keys, rows, field types, references and missing group fields run the original body after all generated temporary references are released. Fully qualified builtin validation prevents namespace shadowing. Extra index storage and eager input inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function firstRows(array $keys, array $rows)
{
    $result = [];
    <warning descr="Index first matching rows: repeated scans can become expected O(n+m) lookups.">foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($row['group'] === $key) {
                $result[$key] = $row;
                break;
            }
        }
    }</warning>

    return $result;
}
```

```php
<?php

function firstRows(array $keys, array $rows)
{
    if ($keys === array()) {
        return array();
    }
    foreach ($keys as $__custosFirstMatchKey => $__custosFirstMatchValue) {
        if (
            (!\is_int($__custosFirstMatchValue) && !\is_string($__custosFirstMatchValue))
            || \ReflectionReference::fromArrayElement($keys, $__custosFirstMatchKey) !== null
        ) {
            unset(
                $__custosFirstMatchKey,
                $__custosFirstMatchValue,
                $__custosFirstMatchRow,
                $__custosFirstMatchFieldKey,
                $__custosFirstMatchFieldValue,
                $__custosFirstMatchTypedKey,
                $__custosFirstMatchFirst,
                $__custosFirstMatchResult
            );
            $result = [];
            foreach ($keys as $key) {
                foreach ($rows as $row) {
                    if ($row['group'] === $key) {
                        $result[$key] = $row;
                        break;
                    }
                }
            }

            return $result;
        }
    }
    unset($__custosFirstMatchKey, $__custosFirstMatchValue);
    $__custosFirstMatchFirst = array();
    foreach ($rows as $__custosFirstMatchKey => $__custosFirstMatchRow) {
        if (
            \ReflectionReference::fromArrayElement($rows, $__custosFirstMatchKey) !== null
            || !\is_array($__custosFirstMatchRow)
            || !\array_key_exists('group', $__custosFirstMatchRow)
            || (!\is_int($__custosFirstMatchRow['group']) && !\is_string($__custosFirstMatchRow['group']))
        ) {
            unset(
                $__custosFirstMatchKey,
                $__custosFirstMatchValue,
                $__custosFirstMatchRow,
                $__custosFirstMatchFieldKey,
                $__custosFirstMatchFieldValue,
                $__custosFirstMatchTypedKey,
                $__custosFirstMatchFirst,
                $__custosFirstMatchResult
            );
            $result = [];
            foreach ($keys as $key) {
                foreach ($rows as $row) {
                    if ($row['group'] === $key) {
                        $result[$key] = $row;
                        break;
                    }
                }
            }

            return $result;
        }
        foreach ($__custosFirstMatchRow as $__custosFirstMatchFieldKey => $__custosFirstMatchFieldValue) {
            if (
                (!\is_scalar($__custosFirstMatchFieldValue) && $__custosFirstMatchFieldValue !== null)
                || \ReflectionReference::fromArrayElement($__custosFirstMatchRow, $__custosFirstMatchFieldKey) !== null
            ) {
                unset(
                    $__custosFirstMatchKey,
                    $__custosFirstMatchValue,
                    $__custosFirstMatchRow,
                    $__custosFirstMatchFieldKey,
                    $__custosFirstMatchFieldValue,
                    $__custosFirstMatchTypedKey,
                    $__custosFirstMatchFirst,
                    $__custosFirstMatchResult
                );
                $result = [];
                foreach ($keys as $key) {
                    foreach ($rows as $row) {
                        if ($row['group'] === $key) {
                            $result[$key] = $row;
                            break;
                        }
                    }
                }

                return $result;
            }
        }
        unset($__custosFirstMatchFieldKey, $__custosFirstMatchFieldValue);
        $__custosFirstMatchTypedKey = (\is_int(
            $__custosFirstMatchRow['group']
        ) ? 'i:' : 's:').$__custosFirstMatchRow['group'];
        if (!isset($__custosFirstMatchFirst[$__custosFirstMatchTypedKey])) {
            $__custosFirstMatchFirst[$__custosFirstMatchTypedKey] = $__custosFirstMatchRow;
        }
    }
    unset($__custosFirstMatchKey, $__custosFirstMatchRow);
    $__custosFirstMatchResult = array();
    foreach ($keys as $__custosFirstMatchValue) {
        $__custosFirstMatchTypedKey = (\is_int($__custosFirstMatchValue) ? 'i:' : 's:').$__custosFirstMatchValue;
        if (isset($__custosFirstMatchFirst[$__custosFirstMatchTypedKey])) {
            $__custosFirstMatchResult[$__custosFirstMatchValue] = $__custosFirstMatchFirst[$__custosFirstMatchTypedKey];
        }
    }

    return $__custosFirstMatchResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
