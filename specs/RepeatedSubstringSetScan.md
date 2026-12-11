---
id: RepeatedSubstringSetScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedSubstringSetScan

## Summary

Index a repeated set of byte substrings instead of searching every pattern in every text.

## Detection

A function, method or block closure takes exactly two ordinary array parameters. Its complete body initializes an empty output array, iterates the first parameter by value, initializes a false flag, then iterates the second parameter by value. The inner loop tests the resolved global str_contains builtin with the outer and inner values as two ordinary positional arguments. A match assigns true to the flag and immediately breaks the inner loop. Each outer iteration appends the flag to the output, and the callable returns that output.

All parameters, output and iteration locals must have distinct ordinary names. References, defaults, variadics, iteration keys, extra statements, alternate control flow, comments, dynamic names and unresolved or shadowed builtins are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files with an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer foreach statement.
- Severity: warning.
- Message: `Index substring bytes once: repeated substring-set scans can become O(B+T) expected time with O(B) auxiliary space.`

B includes one plus every pattern byte length. T includes one plus every text byte length. These per-entry terms account for empty strings.

## Fix

Offer a risky guarded Aho–Corasick optimization on PHP 8.0 or later. Use it only when both arrays have at least two entries and every entry is a nonreference native string. Validate all entries before constructing or searching the automaton. Smaller collections, unsupported values and reference cells execute the original body after every generated temporary has been cleared, preserving conversions, errors, object lifetimes and empty-set behavior.

Index ordinal bytes in trie transitions, construct failure links in breadth-first order, and propagate terminal states along those links. Complete every state’s transition row for all 256 possible byte values using its already completed failure-state row. This bounds construction by the pattern bytes plus 256 entries per state and gives one transition lookup per text byte. The fixed byte alphabet makes the bounds O(B+T) time and O(B) auxiliary space, with a substantial 256-entry-per-state memory constant. An empty pattern marks the root terminal. Each text starts at the root, follows transitions and failure links, and stops at its first terminal state. Preserve output order, overlapping and duplicate patterns, binary bytes, input keys and input pointers. The index uses storage proportional to the pattern bytes and may inspect values earlier than the original scan, so the quick-fix requires risky opt-in. Fresh local names must avoid every existing local or nested capture. Clear automaton and scan temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

## Examples

```php
<?php

function substringFlags(array $texts, array $patterns)
{
    $out = [];
    <warning descr="Index substring bytes once: repeated substring-set scans can become O(B+T) expected time with O(B) auxiliary space.">foreach ($texts as $text) {
        $found = false;
        foreach ($patterns as $pattern) {
            if (str_contains($text, $pattern)) {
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

function substringFlags(array $texts, array $patterns)
{
    $__custosSubstring62_0Ok = \count($texts) >= 2 && \count($patterns) >= 2;
    if ($__custosSubstring62_0Ok) {
        foreach ($texts as $__custosSubstring62_0Key => $__custosSubstring62_0Value) {
            if (
                !\is_string($__custosSubstring62_0Value)
                || \ReflectionReference::fromArrayElement($texts, $__custosSubstring62_0Key) !== null
            ) {
                $__custosSubstring62_0Ok = false;
                break;
            }
        }
        unset($__custosSubstring62_0Key, $__custosSubstring62_0Value);
    }
    if ($__custosSubstring62_0Ok) {
        foreach ($patterns as $__custosSubstring62_0Key => $__custosSubstring62_0Value) {
            if (
                !\is_string($__custosSubstring62_0Value)
                || \ReflectionReference::fromArrayElement($patterns, $__custosSubstring62_0Key) !== null
            ) {
                $__custosSubstring62_0Ok = false;
                break;
            }
        }
        unset($__custosSubstring62_0Key, $__custosSubstring62_0Value);
    }
    if ($__custosSubstring62_0Ok) {
        $__custosSubstring62_0Edges = array(array());
        $__custosSubstring62_0Terminal = array(false);
        foreach ($patterns as $__custosSubstring62_0Value) {
            $__custosSubstring62_0Node = 0;
            $__custosSubstring62_0Length = \strlen($__custosSubstring62_0Value);
            for ($__custosSubstring62_0Position = 0; $__custosSubstring62_0Position < $__custosSubstring62_0Length; $__custosSubstring62_0Position++) {
                $__custosSubstring62_0Byte = \ord($__custosSubstring62_0Value[$__custosSubstring62_0Position]);
                if (!isset($__custosSubstring62_0Edges[$__custosSubstring62_0Node][$__custosSubstring62_0Byte])) {
                    $__custosSubstring62_0Next = \count($__custosSubstring62_0Edges);
                    $__custosSubstring62_0Edges[$__custosSubstring62_0Node][$__custosSubstring62_0Byte] = $__custosSubstring62_0Next;
                    $__custosSubstring62_0Edges[] = array();
                    $__custosSubstring62_0Terminal[] = false;
                }
                $__custosSubstring62_0Node = $__custosSubstring62_0Edges[$__custosSubstring62_0Node][$__custosSubstring62_0Byte];
            }
            $__custosSubstring62_0Terminal[$__custosSubstring62_0Node] = true;
        }
        $__custosSubstring62_0Failure = array(0);
        $__custosSubstring62_0Queue = array();
        for ($__custosSubstring62_0Byte = 0; $__custosSubstring62_0Byte < 256; $__custosSubstring62_0Byte++) {
            if (isset($__custosSubstring62_0Edges[0][$__custosSubstring62_0Byte])) {
                $__custosSubstring62_0Next = $__custosSubstring62_0Edges[0][$__custosSubstring62_0Byte];
                $__custosSubstring62_0Failure[$__custosSubstring62_0Next] = 0;
                $__custosSubstring62_0Terminal[$__custosSubstring62_0Next] = $__custosSubstring62_0Terminal[$__custosSubstring62_0Next] || $__custosSubstring62_0Terminal[0];
                $__custosSubstring62_0Queue[] = $__custosSubstring62_0Next;
            } else {
                $__custosSubstring62_0Edges[0][$__custosSubstring62_0Byte] = 0;
            }
        }
        for ($__custosSubstring62_0Head = 0; $__custosSubstring62_0Head < \count(
            $__custosSubstring62_0Queue
        ); $__custosSubstring62_0Head++) {
            $__custosSubstring62_0Node = $__custosSubstring62_0Queue[$__custosSubstring62_0Head];
            $__custosSubstring62_0State = $__custosSubstring62_0Failure[$__custosSubstring62_0Node];
            for ($__custosSubstring62_0Byte = 0; $__custosSubstring62_0Byte < 256; $__custosSubstring62_0Byte++) {
                if (isset($__custosSubstring62_0Edges[$__custosSubstring62_0Node][$__custosSubstring62_0Byte])) {
                    $__custosSubstring62_0Next = $__custosSubstring62_0Edges[$__custosSubstring62_0Node][$__custosSubstring62_0Byte];
                    $__custosSubstring62_0Failure[$__custosSubstring62_0Next] = $__custosSubstring62_0Edges[$__custosSubstring62_0State][$__custosSubstring62_0Byte];
                    $__custosSubstring62_0Terminal[$__custosSubstring62_0Next] = $__custosSubstring62_0Terminal[$__custosSubstring62_0Next] || $__custosSubstring62_0Terminal[$__custosSubstring62_0Failure[$__custosSubstring62_0Next]];
                    $__custosSubstring62_0Queue[] = $__custosSubstring62_0Next;
                } else {
                    $__custosSubstring62_0Edges[$__custosSubstring62_0Node][$__custosSubstring62_0Byte] = $__custosSubstring62_0Edges[$__custosSubstring62_0State][$__custosSubstring62_0Byte];
                }
            }
        }
        $out = array();
        foreach ($texts as $__custosSubstring62_0Value) {
            $__custosSubstring62_0Node = 0;
            $__custosSubstring62_0Match = $__custosSubstring62_0Terminal[0];
            $__custosSubstring62_0Length = \strlen($__custosSubstring62_0Value);
            for (
                $__custosSubstring62_0Position = 0; !$__custosSubstring62_0Match
                && $__custosSubstring62_0Position < $__custosSubstring62_0Length; $__custosSubstring62_0Position++
            ) {
                $__custosSubstring62_0Byte = \ord($__custosSubstring62_0Value[$__custosSubstring62_0Position]);
                $__custosSubstring62_0Node = $__custosSubstring62_0Edges[$__custosSubstring62_0Node][$__custosSubstring62_0Byte];
                $__custosSubstring62_0Match = $__custosSubstring62_0Terminal[$__custosSubstring62_0Node];
            }
            $out[] = $__custosSubstring62_0Match;
        }
        unset(
            $__custosSubstring62_0Ok,
            $__custosSubstring62_0Key,
            $__custosSubstring62_0Value,
            $__custosSubstring62_0Edges,
            $__custosSubstring62_0Terminal,
            $__custosSubstring62_0Node,
            $__custosSubstring62_0Length,
            $__custosSubstring62_0Position,
            $__custosSubstring62_0Byte,
            $__custosSubstring62_0Next,
            $__custosSubstring62_0Match,
            $__custosSubstring62_0Failure,
            $__custosSubstring62_0Queue,
            $__custosSubstring62_0Head,
            $__custosSubstring62_0State
        );

        return $out;
    }
    unset(
        $__custosSubstring62_0Ok,
        $__custosSubstring62_0Key,
        $__custosSubstring62_0Value,
        $__custosSubstring62_0Edges,
        $__custosSubstring62_0Terminal,
        $__custosSubstring62_0Node,
        $__custosSubstring62_0Length,
        $__custosSubstring62_0Position,
        $__custosSubstring62_0Byte,
        $__custosSubstring62_0Next,
        $__custosSubstring62_0Match,
        $__custosSubstring62_0Failure,
        $__custosSubstring62_0Queue,
        $__custosSubstring62_0Head,
        $__custosSubstring62_0State
    );

    $out = [];
    foreach ($texts as $text) {
        $found = false;
        foreach ($patterns as $pattern) {
            if (str_contains($text, $pattern)) {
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
