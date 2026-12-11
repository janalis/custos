---
id: RepeatedSuffixSetScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedSuffixSetScan

## Summary

Index suffix bytes once instead of comparing every suffix against every input string.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty output list. For each input string it initializes a boolean result to false, scans the suffix array, and on a true global str_ends_with result sets the boolean true and breaks. It appends that boolean to the output list and returns the list. Require exact bodies, ordinary distinct locals, by-value loops without key binding, and ordinary positional builtin arguments. Exclude extra work, alternative branches, references, defaults, variadic parameters, superglobals, ticks and observable source-line constants. Closures must not capture any variable by reference or capture any algorithm-role local by value. Strict-types declarations are allowed.

## Exceptions (no report)

Exclude reversed string/suffix arguments, prefix tests, loose or altered predicates, keyed output, missing or changed breaks, externally observable locals, and callable reference escapes. A repeated comparison alone does not justify changing unknown behavior.

## Report

- Range: the outer input loop.
- Severity: warning.
- Message: `Index suffix bytes once: repeated suffix-set scans can become O(B+T) expected time with O(B) auxiliary space.`

B is the suffix count plus their total byte length. T is the input count plus the total input byte length examined, accounting for constant work even for empty strings. The direct algorithm can repeatedly compare suffix bytes for every input; actual runtime depends on early matches and string lengths. Byte-edge lookup assumes ordinary expected constant-time hash access. This is a repeated-work bound, not a universal speedup claim.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-callable rewrite. Fully validate both arrays as nonreferenced string cells before using an index. Use the indexed path only with at least two input strings and at least two suffixes. Unsupported types, references or smaller collections execute the original body after generated temporary cleanup, preserving coercions, errors and side effects.

Build a private flat trie of suffix bytes traversed from the final byte toward the first. Use byte ordinals as edge keys so numeric-looking bytes retain byte identity and no PHP array-key coercion changes the index. An empty suffix marks the root terminal. Traverse each input string backward and return true at the first terminal node, or false when no edge matches before termination. Preserve empty and binary strings, duplicate suffixes, original input order, duplicate inputs, sequential output keys, and the output pointer at its first entry. No locale, encoding, character decoding or whole-string reversal is involved.

Generated locals remain private. Exclude files with ticks or line-number magic constants and callable scopes that expose local references. Extra index memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function hasAnySuffix(array $strings, array $suffixes)
{
    $result = [];
    <warning descr="Index suffix bytes once: repeated suffix-set scans can become O(B+T) expected time with O(B) auxiliary space.">foreach ($strings as $string) {
        $found = false;
        foreach ($suffixes as $suffix) {
            if (str_ends_with($string, $suffix)) {
                $found = true;
                break;
            }
        }
        $result[] = $found;
    }</warning>

    return $result;
}
```

```php
<?php

function hasAnySuffix(array $strings, array $suffixes)
{
    $__custosStringTrie62_0Ok = \count($strings) >= 2 && \count($suffixes) >= 2;
    if ($__custosStringTrie62_0Ok) {
        foreach ($strings as $__custosStringTrie62_0Key => $__custosStringTrie62_0Value) {
            if (
                !\is_string($__custosStringTrie62_0Value)
                || \ReflectionReference::fromArrayElement($strings, $__custosStringTrie62_0Key) !== null
            ) {
                $__custosStringTrie62_0Ok = false;
                break;
            }
        }
        unset($__custosStringTrie62_0Key, $__custosStringTrie62_0Value);
    }
    if ($__custosStringTrie62_0Ok) {
        foreach ($suffixes as $__custosStringTrie62_0Key => $__custosStringTrie62_0Value) {
            if (
                !\is_string($__custosStringTrie62_0Value)
                || \ReflectionReference::fromArrayElement($suffixes, $__custosStringTrie62_0Key) !== null
            ) {
                $__custosStringTrie62_0Ok = false;
                break;
            }
        }
        unset($__custosStringTrie62_0Key, $__custosStringTrie62_0Value);
    }
    if ($__custosStringTrie62_0Ok) {
        $__custosStringTrie62_0Edges = array(array());
        $__custosStringTrie62_0Terminal = array(false);
        foreach ($suffixes as $__custosStringTrie62_0Value) {
            $__custosStringTrie62_0Node = 0;
            $__custosStringTrie62_0Length = \strlen($__custosStringTrie62_0Value);
            for ($__custosStringTrie62_0Position = 0; $__custosStringTrie62_0Position < $__custosStringTrie62_0Length; $__custosStringTrie62_0Position++) {
                $__custosStringTrie62_0Byte = \ord(
                    $__custosStringTrie62_0Value[$__custosStringTrie62_0Length - 1 - $__custosStringTrie62_0Position]
                );
                if (!isset($__custosStringTrie62_0Edges[$__custosStringTrie62_0Node][$__custosStringTrie62_0Byte])) {
                    $__custosStringTrie62_0Next = \count($__custosStringTrie62_0Edges);
                    $__custosStringTrie62_0Edges[$__custosStringTrie62_0Node][$__custosStringTrie62_0Byte] = $__custosStringTrie62_0Next;
                    $__custosStringTrie62_0Edges[] = array();
                    $__custosStringTrie62_0Terminal[] = false;
                }
                $__custosStringTrie62_0Node = $__custosStringTrie62_0Edges[$__custosStringTrie62_0Node][$__custosStringTrie62_0Byte];
            }
            $__custosStringTrie62_0Terminal[$__custosStringTrie62_0Node] = true;
        }
        $result = array();
        foreach ($strings as $__custosStringTrie62_0Value) {
            $__custosStringTrie62_0Node = 0;
            $__custosStringTrie62_0Match = $__custosStringTrie62_0Terminal[0];
            $__custosStringTrie62_0Length = \strlen($__custosStringTrie62_0Value);
            for (
                $__custosStringTrie62_0Position = 0; !$__custosStringTrie62_0Match
                && $__custosStringTrie62_0Position < $__custosStringTrie62_0Length; $__custosStringTrie62_0Position++
            ) {
                $__custosStringTrie62_0Byte = \ord(
                    $__custosStringTrie62_0Value[$__custosStringTrie62_0Length - 1 - $__custosStringTrie62_0Position]
                );
                if (!isset($__custosStringTrie62_0Edges[$__custosStringTrie62_0Node][$__custosStringTrie62_0Byte])) {
                    break;
                }
                $__custosStringTrie62_0Node = $__custosStringTrie62_0Edges[$__custosStringTrie62_0Node][$__custosStringTrie62_0Byte];
                $__custosStringTrie62_0Match = $__custosStringTrie62_0Terminal[$__custosStringTrie62_0Node];
            }
            $result[] = $__custosStringTrie62_0Match;
        }
        unset(
            $__custosStringTrie62_0Ok,
            $__custosStringTrie62_0Key,
            $__custosStringTrie62_0Value,
            $__custosStringTrie62_0Edges,
            $__custosStringTrie62_0Terminal,
            $__custosStringTrie62_0Node,
            $__custosStringTrie62_0Length,
            $__custosStringTrie62_0Position,
            $__custosStringTrie62_0Byte,
            $__custosStringTrie62_0Next,
            $__custosStringTrie62_0Match
        );

        return $result;
    }
    unset(
        $__custosStringTrie62_0Ok,
        $__custosStringTrie62_0Key,
        $__custosStringTrie62_0Value,
        $__custosStringTrie62_0Edges,
        $__custosStringTrie62_0Terminal,
        $__custosStringTrie62_0Node,
        $__custosStringTrie62_0Length,
        $__custosStringTrie62_0Position,
        $__custosStringTrie62_0Byte,
        $__custosStringTrie62_0Next,
        $__custosStringTrie62_0Match
    );

    $result = [];
    foreach ($strings as $string) {
        $found = false;
        foreach ($suffixes as $suffix) {
            if (str_ends_with($string, $suffix)) {
                $found = true;
                break;
            }
        }
        $result[] = $found;
    }

    return $result;
}
```

## Divergences

Native rule; no upstream counterpart.
