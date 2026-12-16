---
id: RepeatedPrefixSetScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedPrefixSetScan

## Summary

Index a repeated set of byte prefixes instead of scanning every prefix for every string.

## Detection

A function, method or block closure takes exactly two ordinary array parameters. Its complete body initializes an empty output array, iterates the first parameter by value, initializes a false flag, then iterates the second parameter by value. The inner loop tests the resolved global str_starts_with builtin with the outer and inner values as two ordinary positional arguments. A match assigns true to the flag and immediately breaks the inner loop. Each outer iteration appends the flag to the output, and the callable returns that output.

All parameters, output and iteration locals must have distinct ordinary names.

## Exceptions (no report)

- E1. References, defaults, variadics, keys, extra statements, alternate control flow, comments, dynamic names and unresolved or shadowed builtins are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files with an explicit __LINE__ constant are excluded.

## Report

- Range: the outer foreach statement.
- Severity: warning.
- Message: `Index prefix bytes once: repeated prefix-set scans can become O(B+T) expected time with O(B) auxiliary space.`

## Fix

None. When both arrays hold only strings without references, index the prefix bytes once in a trie, marking a node terminal where a prefix ends, then walk each text from its first byte until a terminal node or a missing edge. With B the sum of one plus each prefix byte length and T the sum of one plus each text byte count examined, this takes O(B+T) expected time and O(B) extra memory. The rewrite is left to the developer because a safe automatic version would have to validate every entry and keep the original loops as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function prefixFlags(array $texts, array $prefixes)
{
    $out = [];
    <warning descr="Index prefix bytes once: repeated prefix-set scans can become O(B+T) expected time with O(B) auxiliary space.">foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_starts_with($text, $prefix)) {
                $found = true;
                break;
            }
        }
        $out[] = $found;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
