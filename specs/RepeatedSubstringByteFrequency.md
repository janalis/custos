---
id: RepeatedSubstringByteFrequency
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedSubstringByteFrequency

## Summary

Index byte positions once instead of copying and counting every queried substring. Repeated O(q*w) copying and scanning can become O(n+q log n) time with O(n) auxiliary space, excluding output.

## Detection

A function, method or closure with ordinary string-text and array-query parameters initializes an empty output list. Each query appends global substr_count(global substr(text, query[0], query[1]), query[2]), then the callable returns the list. Require exact bodies, distinct ordinary locals, positional resolved builtin arguments, square-bracket query indexes and by-value iteration without key binding. Exclude reference callables, reference/default/variadic parameters, superglobals, reference captures and captured algorithm-role locals.

Also recognize a query body containing exactly an ordinary local assignment from the same substring call followed immediately by appending the resolved global substring count of that local and query index two. The slice local is distinct from every existing role, has no other use, and cannot be reference-bound or captured.

## Exceptions (no report)

Exclude alternate argument roles, extra builtin arguments, keyed output, additional work and unrecognized or shadowed calls.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index substring byte positions: repeated slicing and counting can become O(n+q log n) time with O(n) auxiliary space.`

n is text byte length, q is query count and w is substring byte length. This models byte matching, not character or locale equivalence, and does not promise every workload is faster.

## Fix

On PHP 8.0 or later offer a risky guarded whole-callable rewrite. Require at least two text bytes and at least as many queries as bytes. Fully validate queries as exact nonreferenced triples with nonnegative integer offsets and lengths and nonreferenced one-byte string needles. Negative ranges, empty or multibyte needles, other unsupported types and referenced cells execute the original body after temporary cleanup. Preserve native empty-needle errors, coercions, warnings and non-overlapping multibyte counting through that fallback.

Build ascending text-position lists indexed by byte ordinals. For each query clamp length by remaining text bytes before adding the offset, returning zero for empty and out-of-range substrings. Subtract the lower-bound positions at the range start and exclusive end for the requested byte. Preserve binary strings, invalid UTF-8, query order, duplicate queries, sequential output keys and output-pointer behavior. Avoid endpoint overflow and use fresh private locals.

Reject comments, ticks, files with line-number magic constants and observable reference bindings. Eager validation and additional storage require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no explicit gating. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function byteCounts(string $text, array $queries)
{
    $out = [];
    <warning descr="Index substring byte positions: repeated slicing and counting can become O(n+q log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $out[] = substr_count(substr($text, $query[0], $query[1]), $query[2]);
    }</warning>

    return $out;
}
```

## Divergences

Native rule; no upstream counterpart.
