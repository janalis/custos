---
id: RepeatedByteCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedByteCount

## Summary

Count byte frequencies once when a pure function repeatedly counts single-byte needles in the same string.

## Detection

A named function with two ordinary, nonreference parameters, string text followed by an array of needles, contains exactly three statements: initialize a separate local output to an empty array, iterate needles by value without a key variable, and return the output. The foreach body only appends the result of the global substr_count call with exactly two ordinary positional arguments: the text parameter and current needle. Text, needle array, output and current needle names must differ. The function does not return by reference, use variadic or default parameters, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Reference or keyed iteration, reused outputs, extra loop behavior, explicit count offsets or lengths, alternate return values, shadowed functions, named arguments, unpacking and partial calls are excluded.
- E2. The rule does not treat arbitrary substring counting as byte-frequency counting.

## Report

- Range: the foreach loop.
- Severity: warning.
- Message: `Count byte frequencies once: O(n*m) repeated counting can become O(n+m) time for single-byte needles.`

Here n is the text byte length and m is the needle count. The frequency table has at most 256 entries; the result list is returned output rather than auxiliary storage.

## Fix

No quick-fix.

When every needle is a one-byte string and no needle element is a reference, the text can be scanned once to build a table of byte counts, and each needle's count is then a table lookup; the cost drops to the text length plus the needle count, using a table of at most 256 entries. Empty, longer or non-string needles keep the original substring semantics, so a hand-written version must check the needles first and fall back for them. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function frequencies(string $text, array $needles)
{
    $result = [];
    <warning descr="Count byte frequencies once: O(n*m) repeated counting can become O(n+m) time for single-byte needles.">foreach ($needles as $needle) {
        $result[] = substr_count($text, $needle);
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
