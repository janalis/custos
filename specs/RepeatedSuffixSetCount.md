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

Exclude boolean existence scans, loose/altered predicates, reversed operands, changed increments, keyed output and custom builtins.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index suffix multiplicities: repeated suffix-set counting can become O(B+T) expected time with O(B) auxiliary space.`

B counts suffixes plus their total bytes; T counts texts plus bytes examined. Hash lookup assumes ordinary average-case behavior. This is a repeated-work bound, not a universal speedup claim.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Fully validate both arrays as nonreferenced string cells and require at least two texts and two suffixes. Otherwise execute the original body after temporary cleanup. Build a flat trie with ordinal byte edges read from the final byte to the first and terminal multiplicities. Each empty suffix increments the root count; duplicates increment the same terminal. For each text add root multiplicity and each terminal visited along its reversed byte path, stopping at the first missing edge. Preserve arbitrary bytes, input order, duplicate texts, sequential output keys and pointer behavior.

Reject comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in; unsupported values/references retain native coercions, errors and side effects through fallback.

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

Native rule; no upstream counterpart.
