---
id: RepeatedPrefixSetScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedPrefixSetScan

## Summary

Index a repeated set of byte prefixes instead of scanning every prefix for every string.

## Detection

A function, method or block closure takes exactly two ordinary array parameters. Its complete body initializes an empty output array, iterates the first parameter by value, initializes a false flag, then iterates the second parameter by value. The inner loop tests the resolved global str_starts_with builtin with the outer and inner values as two ordinary positional arguments. A match assigns true to the flag and immediately breaks the inner loop. Each outer iteration appends the flag to the output, and the callable returns that output.

All parameters, output and iteration locals must have distinct ordinary names. References, defaults, variadics, keys, extra statements, alternate control flow, comments, dynamic names and unresolved or shadowed builtins are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files with an explicit __LINE__ constant are excluded.

## Report

- Range: the outer foreach statement.
- Severity: warning.
- Message: `Index prefix bytes once: repeated prefix-set scans can become O(B+T) expected time with O(B) auxiliary space.`

## Fix

Offer a risky guarded trie optimization on PHP 8.0 or later. Use it only when both arrays have at least two entries and every entry is a nonreference native string. Validate all entries before building or searching the index. Unsupported values, reference cells and smaller collections execute the original body after all generated temporaries have been cleared, preserving conversions, errors, object lifetimes and empty-set behavior.

Let B be the sum of one plus each prefix byte length and T the sum of one plus each text byte count examined. The per-entry terms include empty strings. Index bytes by ordinal values in a trie, marking the root terminal for an empty prefix. For each text, stop at the first terminal node or missing edge. Preserve output order, binary bytes, duplicate and overlapping prefixes, input keys and input pointers. The fast path uses storage proportional to the pattern bytes and may inspect inputs earlier than the original scan, so the quick-fix requires risky opt-in. Fresh local names must avoid every existing local or nested capture. Clear index and scan temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

## Examples

```php
<?php

function prefixFlags(array $texts, array $prefixes)
{
    $out = [];
    <warning descr="Index prefix bytes once: repeated prefix-set scans can become O(B+T) expected time with O(B) auxiliary space.">foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_starts_with($text, $prefix)) {
                $found = true;
                break;
            }
        }
        $out[] = $found;
    }</warning>

    return $out;
}
```

```php
<?php

function prefixFlags(array $texts, array $prefixes)
{
    $__custosStringTrie59_0Ok = \count($texts) >= 2 && \count($prefixes) >= 2;
    if ($__custosStringTrie59_0Ok) {
        foreach ($texts as $__custosStringTrie59_0Key => $__custosStringTrie59_0Value) {
            if (
                !\is_string($__custosStringTrie59_0Value)
                || \ReflectionReference::fromArrayElement($texts, $__custosStringTrie59_0Key) !== null
            ) {
                $__custosStringTrie59_0Ok = false;
                break;
            }
        }
        unset($__custosStringTrie59_0Key, $__custosStringTrie59_0Value);
    }
    if ($__custosStringTrie59_0Ok) {
        foreach ($prefixes as $__custosStringTrie59_0Key => $__custosStringTrie59_0Value) {
            if (
                !\is_string($__custosStringTrie59_0Value)
                || \ReflectionReference::fromArrayElement($prefixes, $__custosStringTrie59_0Key) !== null
            ) {
                $__custosStringTrie59_0Ok = false;
                break;
            }
        }
        unset($__custosStringTrie59_0Key, $__custosStringTrie59_0Value);
    }
    if ($__custosStringTrie59_0Ok) {
        $__custosStringTrie59_0Edges = array(array());
        $__custosStringTrie59_0Terminal = array(false);
        foreach ($prefixes as $__custosStringTrie59_0Value) {
            $__custosStringTrie59_0Node = 0;
            $__custosStringTrie59_0Length = \strlen($__custosStringTrie59_0Value);
            for ($__custosStringTrie59_0Position = 0; $__custosStringTrie59_0Position < $__custosStringTrie59_0Length; $__custosStringTrie59_0Position++) {
                $__custosStringTrie59_0Byte = \ord($__custosStringTrie59_0Value[$__custosStringTrie59_0Position]);
                if (!isset($__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte])) {
                    $__custosStringTrie59_0Next = \count($__custosStringTrie59_0Edges);
                    $__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte] = $__custosStringTrie59_0Next;
                    $__custosStringTrie59_0Edges[] = array();
                    $__custosStringTrie59_0Terminal[] = false;
                }
                $__custosStringTrie59_0Node = $__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte];
            }
            $__custosStringTrie59_0Terminal[$__custosStringTrie59_0Node] = true;
        }
        $out = array();
        foreach ($texts as $__custosStringTrie59_0Value) {
            $__custosStringTrie59_0Node = 0;
            $__custosStringTrie59_0Match = $__custosStringTrie59_0Terminal[0];
            $__custosStringTrie59_0Length = \strlen($__custosStringTrie59_0Value);
            for (
                $__custosStringTrie59_0Position = 0; !$__custosStringTrie59_0Match
                && $__custosStringTrie59_0Position < $__custosStringTrie59_0Length; $__custosStringTrie59_0Position++
            ) {
                $__custosStringTrie59_0Byte = \ord($__custosStringTrie59_0Value[$__custosStringTrie59_0Position]);
                if (!isset($__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte])) {
                    break;
                }
                $__custosStringTrie59_0Node = $__custosStringTrie59_0Edges[$__custosStringTrie59_0Node][$__custosStringTrie59_0Byte];
                $__custosStringTrie59_0Match = $__custosStringTrie59_0Terminal[$__custosStringTrie59_0Node];
            }
            $out[] = $__custosStringTrie59_0Match;
        }
        unset(
            $__custosStringTrie59_0Ok,
            $__custosStringTrie59_0Key,
            $__custosStringTrie59_0Value,
            $__custosStringTrie59_0Edges,
            $__custosStringTrie59_0Terminal,
            $__custosStringTrie59_0Node,
            $__custosStringTrie59_0Length,
            $__custosStringTrie59_0Position,
            $__custosStringTrie59_0Byte,
            $__custosStringTrie59_0Next,
            $__custosStringTrie59_0Match
        );

        return $out;
    }
    unset(
        $__custosStringTrie59_0Ok,
        $__custosStringTrie59_0Key,
        $__custosStringTrie59_0Value,
        $__custosStringTrie59_0Edges,
        $__custosStringTrie59_0Terminal,
        $__custosStringTrie59_0Node,
        $__custosStringTrie59_0Length,
        $__custosStringTrie59_0Position,
        $__custosStringTrie59_0Byte,
        $__custosStringTrie59_0Next,
        $__custosStringTrie59_0Match
    );

    $out = [];
    foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_starts_with($text, $prefix)) {
                $found = true;
                break;
            }
        }
        $out[] = $found;
    }

    return $out;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
