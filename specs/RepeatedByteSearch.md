---
id: RepeatedByteSearch
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedByteSearch

## Summary

Index first byte positions when a pure function repeatedly searches one string for single-byte needles.

## Detection

A named function with two ordinary, nonreference parameters, string text followed by an array of needles, contains exactly three statements: initialize a separate local output to an empty array, iterate needles by value without a key variable, and return the output. The foreach body only appends the result of the global strpos call with exactly two ordinary positional arguments: the text parameter and current needle. Text, needle array, output and current needle names must differ. The function does not return by reference, use variadic or default parameters, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Reference or keyed iteration, reused outputs, extra loop behavior, an explicit strpos offset, alternate return values, shadowed functions, named arguments, unpacking and partial calls are excluded.
- E2. The rule does not assume arbitrary substring search is a single-byte operation.

## Report

- Range: the foreach loop.
- Severity: warning.
- Message: `Index first byte positions: O(n*m) repeated searching can become O(n+m) time for single-byte needles.`

Here n is the text byte length and m is the needle count. The position table has at most 256 entries, independent of n and m; the result list is returned output rather than auxiliary storage.

## Fix

No quick-fix. When every needle is a one-byte string held without references, scan the text once to record the first offset of each byte value in a table of at most 256 entries, then look each needle up in that table, keeping offset zero as an integer and returning false for absent bytes. This takes O(n+m) time. The rewrite is left to the developer because a safe automatic version would have to validate every needle and keep the original loop as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function positions(string $text, array $needles)
{
    $result = [];
    <warning descr="Index first byte positions: O(n*m) repeated searching can become O(n+m) time for single-byte needles.">foreach ($needles as $needle) {
        $result[] = strpos($text, $needle);
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
