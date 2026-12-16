---
id: RepeatedPrefixSetCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedPrefixSetCount

## Summary

Count matching prefix occurrences through a byte trie instead of comparing every pattern to every text. Repeated scans can become O(B+T) expected time with O(B) auxiliary space, excluding output.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty output list. For each text initialize a counter to integer zero, scan prefixes, increment for every true global str_starts_with(text, prefix), append the count and return the output. Require exact bodies, positional arguments, distinct ordinary locals and by-value loops without keys. There is no break: duplicate patterns and empty prefixes count individually. Exclude reference callables/parameters/captures, captured algorithm-role locals, defaults, variadics, superglobals and extra effects. Also exclude bodies containing comments, ticks declarations and files containing line-number magic constants.

## Exceptions (no report)

- E1. Exclude boolean existence scans, loose/altered predicates, reversed operands, changed increments, keyed output and custom builtins.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index prefix multiplicities: repeated prefix-set counting can become O(B+T) expected time with O(B) auxiliary space.`

B counts prefixes plus their total bytes; T counts texts plus bytes examined. Hash lookup assumes ordinary average-case behavior. This is a repeated-work bound, not a universal speedup claim.

## Fix

None. When every text and prefix is a string, a hand-written version can build a byte trie of the prefixes once, storing at each node how many prefixes end there, with empty prefixes counted at the root. Each text then walks the trie byte by byte, adding the counts of the nodes it visits and stopping at the first missing edge, for expected time linear in the total bytes and O(B) extra memory. It is left to the developer because a safe automatic rewrite, which must validate both arrays and keep the original loops for other values, would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function prefixCounts(array $texts, array $prefixes)
{
    $out = [];
    <warning descr="Index prefix multiplicities: repeated prefix-set counting can become O(B+T) expected time with O(B) auxiliary space.">foreach ($texts as $text) {
        $count = 0;
        foreach ($prefixes as $prefix) {
            if (str_starts_with($text, $prefix)) {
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
