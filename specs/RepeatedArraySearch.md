---
id: RepeatedArraySearch
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedArraySearch

## Summary

Index the first matching key instead of repeatedly scanning the haystack: O(n*m) strict searches become expected O(n+m) with O(m) auxiliary space.

## Detection

A function with two ordinary array parameters initializes an empty output list, iterates over needles, appends the result of array_search for that needle in the haystack with literal true strictness, and returns the output. The needle, input collections and result are distinct variables. Iteration has no key or reference binding and no additional work. Calls resolve to the builtin with exactly three ordinary positional arguments. Exclude default, reference and variadic parameters, comments, ticks and superglobals.

## Exceptions (no report)

Exclude loose search, custom search functions, named or unpacked arguments, alternative algorithms, reference iteration and additional statements.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index first matching keys: O(n*m) strict searches become expected O(n+m) with O(m) auxiliary space; preserve original keys and false for missing values.`

The dimensions n and m count needles and haystack entries. Hash access uses expected unit-cost indexing; hashing strings also depends on value length.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite accepting only nonreferenced integer and string elements. Build type-prefixed keys that distinguish integers from numeric strings. Keep the original key of the first matching haystack entry, including key zero and the empty string. Append one result per needle, with literal false when absent. Preserve needle order, duplicate needles, list output keys and the first-element internal pointer. Release all generated temporaries before running the original body for unsupported input. Eager validation and extra memory require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function firstPositions(array $needles, array $haystack)
{
    $positions = [];
    <warning descr="Index first matching keys: O(n*m) strict searches become expected O(n+m) with O(m) auxiliary space; preserve original keys and false for missing values.">foreach ($needles as $needle) {
        $positions[] = array_search($needle, $haystack, true);
    }</warning>

    return $positions;
}
```

```php
<?php

function firstPositions(array $needles, array $haystack)
{
    foreach ($needles as $__custosArraySearchKey => $__custosArraySearchValue) {
        if (
            (!\is_int($__custosArraySearchValue) && !\is_string($__custosArraySearchValue))
            || \ReflectionReference::fromArrayElement($needles, $__custosArraySearchKey) !== null
        ) {
            unset(
                $__custosArraySearchIndex,
                $__custosArraySearchResult,
                $__custosArraySearchKey,
                $__custosArraySearchValue,
                $__custosArraySearchHash
            );
            $positions = [];
            foreach ($needles as $needle) {
                $positions[] = array_search($needle, $haystack, true);
            }

            return $positions;
        }
    }
    $__custosArraySearchIndex = array();
    foreach ($haystack as $__custosArraySearchKey => $__custosArraySearchValue) {
        if (
            (!\is_int($__custosArraySearchValue) && !\is_string($__custosArraySearchValue))
            || \ReflectionReference::fromArrayElement($haystack, $__custosArraySearchKey) !== null
        ) {
            unset(
                $__custosArraySearchIndex,
                $__custosArraySearchResult,
                $__custosArraySearchKey,
                $__custosArraySearchValue,
                $__custosArraySearchHash
            );
            $positions = [];
            foreach ($needles as $needle) {
                $positions[] = array_search($needle, $haystack, true);
            }

            return $positions;
        }
        $__custosArraySearchHash = (\is_int($__custosArraySearchValue) ? 'i:' : 's:').$__custosArraySearchValue;
        if (!isset($__custosArraySearchIndex[$__custosArraySearchHash])) {
            $__custosArraySearchIndex[$__custosArraySearchHash] = $__custosArraySearchKey;
        }
    }
    $__custosArraySearchResult = array();
    foreach ($needles as $__custosArraySearchValue) {
        $__custosArraySearchHash = (\is_int($__custosArraySearchValue) ? 'i:' : 's:').$__custosArraySearchValue;
        $__custosArraySearchResult[] = isset(
            $__custosArraySearchIndex[$__custosArraySearchHash]
        ) ? $__custosArraySearchIndex[$__custosArraySearchHash] : false;
    }

    return $__custosArraySearchResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
