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

- E1. Exclude loose search, custom search functions, named or unpacked arguments, alternative algorithms, reference iteration and additional statements.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index first matching keys: O(n*m) strict searches become expected O(n+m) with O(m) auxiliary space; preserve original keys and false for missing values.`

The dimensions n and m count needles and haystack entries. Hash access uses expected unit-cost indexing; hashing strings also depends on value length.

## Fix

None. When needles and haystack hold only integers and strings, a hand-written version can walk the haystack once and store, for each value, the key of its first occurrence in a hash map, keeping integers and numeric strings apart (for example by prefixing the map key with its type). Each needle then costs one lookup, with false when it is absent: expected O(n+m) time with O(m) extra memory. It is left to the developer because a safe automatic rewrite, which must validate every element and keep the original loop for other values, would add more code than it removes.

## Options

None.

## PHP versions

No version restriction.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
