---
id: RepeatedSuffixSetScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedSuffixSetScan

## Summary

Index suffix bytes once instead of comparing every suffix against every input string.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty output list. For each input string it initializes a boolean result to false, scans the suffix array, and on a true global str_ends_with result sets the boolean true and breaks. It appends that boolean to the output list and returns the list. Require exact bodies, ordinary distinct locals, by-value loops without key binding, and ordinary positional builtin arguments. Exclude extra work, alternative branches, references, defaults, variadic parameters, superglobals, ticks and observable source-line constants. Closures must not capture any variable by reference or capture any algorithm-role local by value. Strict-types declarations are allowed.

## Exceptions (no report)

- E1. Exclude reversed string/suffix arguments, prefix tests, loose or altered predicates, keyed output, missing or changed breaks, externally observable locals, and callable reference escapes.
- E2. A repeated comparison alone does not justify changing unknown behavior.

## Report

- Range: the outer input loop.
- Severity: warning.
- Message: `Index suffix bytes once: repeated suffix-set scans can become O(B+T) expected time with O(B) auxiliary space.`

B is the suffix count plus their total byte length. T is the input count plus the total input byte length examined, accounting for constant work even for empty strings. The direct algorithm can repeatedly compare suffix bytes for every input; actual runtime depends on early matches and string lengths. Byte-edge lookup assumes ordinary expected constant-time hash access. This is a repeated-work bound, not a universal speedup claim.

## Fix

None. Building a trie of the suffixes read from their last byte toward the first, then walking each input string backward until a terminal node or a missing edge, answers every lookup in time proportional to the bytes examined instead of once per suffix. The trie needs memory proportional to the total suffix length and assumes every entry of both arrays is a string. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function hasAnySuffix(array $strings, array $suffixes)
{
    $result = [];
    <warning descr="Index suffix bytes once: repeated suffix-set scans can become O(B+T) expected time with O(B) auxiliary space.">foreach ($strings as $string) {
        $found = false;
        foreach ($suffixes as $suffix) {
            if (str_ends_with($string, $suffix)) {
                $found = true;
                break;
            }
        }
        $result[] = $found;
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
