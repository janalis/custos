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

A function, method or closure with two ordinary array parameters initializes an empty output list. For each text initialize a counter to integer zero, scan prefixes, increment for every true global str_starts_with(text, prefix), append the count and return the output. Require exact bodies, positional arguments, distinct ordinary locals and by-value loops without keys. There is no break: duplicate patterns and empty prefixes count individually. Exclude reference callables/parameters/captures, captured algorithm-role locals, defaults, variadics, superglobals and extra effects.

## Exceptions (no report)

Exclude boolean existence scans, loose/altered predicates, reversed operands, changed increments, keyed output and custom builtins.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index prefix multiplicities: repeated prefix-set counting can become O(B+T) expected time with O(B) auxiliary space.`

B counts prefixes plus their total bytes; T counts texts plus bytes examined. Hash lookup assumes ordinary average-case behavior. This is a repeated-work bound, not a universal speedup claim.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Fully validate both arrays as nonreferenced string cells and require at least two texts and two prefixes. Otherwise execute the original body after temporary cleanup. Build a flat trie with ordinal byte edges and terminal multiplicities. Each empty prefix increments the root count; duplicates increment the same terminal. For each text add root multiplicity and each terminal visited along its byte path, stopping at the first missing edge. Preserve arbitrary bytes, input order, duplicate texts, sequential output keys and pointer behavior.

Reject comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in; unsupported values/references retain native coercions, errors and side effects through fallback.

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

```php
<?php

function prefixCounts(array $texts, array $prefixes)
{
    $__custosStringTrie60_0Ok = \count($texts) >= 2 && \count($prefixes) >= 2;
    if ($__custosStringTrie60_0Ok) {
        foreach ($texts as $__custosStringTrie60_0Key => $__custosStringTrie60_0Value) {
            if (
                !\is_string($__custosStringTrie60_0Value)
                || \ReflectionReference::fromArrayElement($texts, $__custosStringTrie60_0Key) !== null
            ) {
                $__custosStringTrie60_0Ok = false;
                break;
            }
        }
        unset($__custosStringTrie60_0Key, $__custosStringTrie60_0Value);
    }
    if ($__custosStringTrie60_0Ok) {
        foreach ($prefixes as $__custosStringTrie60_0Key => $__custosStringTrie60_0Value) {
            if (
                !\is_string($__custosStringTrie60_0Value)
                || \ReflectionReference::fromArrayElement($prefixes, $__custosStringTrie60_0Key) !== null
            ) {
                $__custosStringTrie60_0Ok = false;
                break;
            }
        }
        unset($__custosStringTrie60_0Key, $__custosStringTrie60_0Value);
    }
    if ($__custosStringTrie60_0Ok) {
        $__custosStringTrie60_0Edges = array(array());
        $__custosStringTrie60_0Terminal = array(0);
        foreach ($prefixes as $__custosStringTrie60_0Value) {
            $__custosStringTrie60_0Node = 0;
            $__custosStringTrie60_0Length = \strlen($__custosStringTrie60_0Value);
            for ($__custosStringTrie60_0Position = 0; $__custosStringTrie60_0Position < $__custosStringTrie60_0Length; $__custosStringTrie60_0Position++) {
                $__custosStringTrie60_0Byte = \ord($__custosStringTrie60_0Value[$__custosStringTrie60_0Position]);
                if (!isset($__custosStringTrie60_0Edges[$__custosStringTrie60_0Node][$__custosStringTrie60_0Byte])) {
                    $__custosStringTrie60_0Next = \count($__custosStringTrie60_0Edges);
                    $__custosStringTrie60_0Edges[$__custosStringTrie60_0Node][$__custosStringTrie60_0Byte] = $__custosStringTrie60_0Next;
                    $__custosStringTrie60_0Edges[] = array();
                    $__custosStringTrie60_0Terminal[] = 0;
                }
                $__custosStringTrie60_0Node = $__custosStringTrie60_0Edges[$__custosStringTrie60_0Node][$__custosStringTrie60_0Byte];
            }
            $__custosStringTrie60_0Terminal[$__custosStringTrie60_0Node]++;
        }
        $out = array();
        foreach ($texts as $__custosStringTrie60_0Value) {
            $__custosStringTrie60_0Node = 0;
            $__custosStringTrie60_0Match = $__custosStringTrie60_0Terminal[0];
            $__custosStringTrie60_0Length = \strlen($__custosStringTrie60_0Value);
            for ($__custosStringTrie60_0Position = 0; $__custosStringTrie60_0Position < $__custosStringTrie60_0Length; $__custosStringTrie60_0Position++) {
                $__custosStringTrie60_0Byte = \ord($__custosStringTrie60_0Value[$__custosStringTrie60_0Position]);
                if (!isset($__custosStringTrie60_0Edges[$__custosStringTrie60_0Node][$__custosStringTrie60_0Byte])) {
                    break;
                }
                $__custosStringTrie60_0Node = $__custosStringTrie60_0Edges[$__custosStringTrie60_0Node][$__custosStringTrie60_0Byte];
                $__custosStringTrie60_0Match += $__custosStringTrie60_0Terminal[$__custosStringTrie60_0Node];
            }
            $out[] = $__custosStringTrie60_0Match;
        }
        unset(
            $__custosStringTrie60_0Ok,
            $__custosStringTrie60_0Key,
            $__custosStringTrie60_0Value,
            $__custosStringTrie60_0Edges,
            $__custosStringTrie60_0Terminal,
            $__custosStringTrie60_0Node,
            $__custosStringTrie60_0Length,
            $__custosStringTrie60_0Position,
            $__custosStringTrie60_0Byte,
            $__custosStringTrie60_0Next,
            $__custosStringTrie60_0Match
        );

        return $out;
    }
    unset(
        $__custosStringTrie60_0Ok,
        $__custosStringTrie60_0Key,
        $__custosStringTrie60_0Value,
        $__custosStringTrie60_0Edges,
        $__custosStringTrie60_0Terminal,
        $__custosStringTrie60_0Node,
        $__custosStringTrie60_0Length,
        $__custosStringTrie60_0Position,
        $__custosStringTrie60_0Byte,
        $__custosStringTrie60_0Next,
        $__custosStringTrie60_0Match
    );

    $out = [];
    foreach ($texts as $text) {
        $count = 0;
        foreach ($prefixes as $prefix) {
            if (str_starts_with($text, $prefix)) {
                ++$count;
            }
        }
        $out[] = $count;
    }

    return $out;
}
```

## Divergences

Native rule; no upstream counterpart.
