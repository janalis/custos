---
id: RepeatedSubstringAnagramQueries
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedSubstringAnagramQueries

## Summary

Answer repeated byte-anagram queries from byte-position indexes. Repeated slicing and counting can become O(n + sigma q log n) time with O(n + sigma) auxiliary space, excluding output, where sigma is the number of distinct text bytes and is at most 256.

## Detection

An exact function, method or closure with string text and array query parameters initializes an empty output list. For each query append the strict equality of global count_chars(substr(text, query[0], query[2]), 1) and count_chars(substr(text, query[1], query[2]), 1), then return the list. Require positional arguments, distinct ordinary local roles, an unkeyed by-value loop and no extra effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals. The strict identity comparison is matched with its operands in either order.

The query body may assign the left substring and then the right substring to distinct ordinary locals, followed by the strict comparison of global `count_chars` on each respective local in mode 1. Require exactly those three statements, with no other use, aliasing or capture of either substring local.

## Exceptions (no report)

- E1. Exclude loose comparisons, different modes, operands or bounds, keyed output, additional statements and user-defined builtins.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index substring byte counts: repeated anagram queries can become O(n + sigma q log n) time with O(n + sigma) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

None. A faster version can be written by hand: record, for each distinct byte, the ascending positions where it appears in the text, then answer a query by clamping both ranges, returning false when their lengths differ, and otherwise comparing each byte's count in the two ranges with binary searches. This avoids building two byte-count tables per query, but it only matches the original for queries holding non-negative integer starts and lengths without references. Guarding every other input automatically would add more code than the loop it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction.

## Examples

```php
<?php

function anagramQueries(string $text, array $queries)
{
    $out = [];
    <warning descr="Index substring byte counts: repeated anagram queries can become O(n + sigma q log n) time with O(n + sigma) auxiliary space.">foreach ($queries as $query) {
        $out[] = count_chars(substr($text, $query[0], $query[2]), 1)
            === count_chars(substr($text, $query[1], $query[2]), 1);
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
