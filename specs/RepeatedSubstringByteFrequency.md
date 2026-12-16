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

- E1. Exclude alternate argument roles, extra builtin arguments, keyed output, additional work and unrecognized or shadowed calls.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index substring byte positions: repeated slicing and counting can become O(n+q log n) time with O(n) auxiliary space.`

n is text byte length, q is query count and w is substring byte length. This models byte matching, not character or locale equivalence, and does not promise every workload is faster.

## Fix

None. A faster version can be written by hand: record, for each byte value, the ascending positions where it appears in the text, then answer each query by binary-searching the start and end of its clamped range in the needle byte's list and subtracting. This takes O(n + q*log(n)) time with O(n) extra memory, but it only matches the original when every needle is exactly one byte and every query holds non-negative integer offsets and lengths, without references. Guarding every other input automatically would add more code than the loop it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no explicit gating.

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

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
