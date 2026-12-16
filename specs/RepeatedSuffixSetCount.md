---
id: RepeatedSuffixSetCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedSuffixSetCount

## Summary

Count matching suffix occurrences through a byte trie instead of comparing every pattern to every text. Repeated scans can become O(B+T) expected time with O(B) auxiliary space, excluding output.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty output list. For each text initialize a counter to integer zero, scan suffixes, increment for every true global str_ends_with(text, suffix), append the count and return the output. Require exact bodies, positional arguments, distinct ordinary locals and by-value loops without keys. There is no break: duplicate patterns and empty suffixes count individually. Exclude reference callables/parameters/captures, captured algorithm-role locals, defaults, variadics, superglobals and extra effects.

## Exceptions (no report)

- E1. Exclude boolean existence scans, loose/altered predicates, reversed operands, changed increments, keyed output and custom builtins.
- E2. Comments in the body, ticks and files using line-number magic constants are also excluded.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index suffix multiplicities: repeated suffix-set counting can become O(B+T) expected time with O(B) auxiliary space.`

B counts suffixes plus their total bytes; T counts texts plus bytes examined. Hash lookup assumes ordinary average-case behavior. This is a repeated-work bound, not a universal speedup claim.

## Fix

None. Insert every suffix into a trie keyed by bytes read from the last byte backwards, storing how many suffixes end at each node (an empty suffix counts at the root). Each text then walks its own bytes from the end, adding the counts of the nodes it visits until an edge is missing, for O(B+T) expected time. This only matches the original when both arrays hold plain strings without reference elements. Validating that at runtime and keeping the original loops as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function suffixCounts(array $texts, array $suffixes)
{
    $out = [];
    <warning descr="Index suffix multiplicities: repeated suffix-set counting can become O(B+T) expected time with O(B) auxiliary space.">foreach ($texts as $text) {
        $count = 0;
        foreach ($suffixes as $suffix) {
            if (str_ends_with($text, $suffix)) {
                ++$count;
            }
        }
        $out[] = $count;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
