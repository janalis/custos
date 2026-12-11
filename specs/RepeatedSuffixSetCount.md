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

```php
<?php

function suffixCounts(array $texts, array $suffixes)
{
    $__custosStringTrie60_0Ok = \count($texts) >= 2 && \count($suffixes) >= 2;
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
        foreach ($suffixes as $__custosStringTrie60_0Key => $__custosStringTrie60_0Value) {
            if (
                !\is_string($__custosStringTrie60_0Value)
                || \ReflectionReference::fromArrayElement($suffixes, $__custosStringTrie60_0Key) !== null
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
        foreach ($suffixes as $__custosStringTrie60_0Value) {
            $__custosStringTrie60_0Node = 0;
            $__custosStringTrie60_0Length = \strlen($__custosStringTrie60_0Value);
            for ($__custosStringTrie60_0Position = $__custosStringTrie60_0Length - 1; $__custosStringTrie60_0Position >= 0; $__custosStringTrie60_0Position--) {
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
            for ($__custosStringTrie60_0Position = $__custosStringTrie60_0Length - 1; $__custosStringTrie60_0Position >= 0; $__custosStringTrie60_0Position--) {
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
        foreach ($suffixes as $suffix) {
            if (str_ends_with($text, $suffix)) {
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
