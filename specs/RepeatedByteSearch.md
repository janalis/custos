---
id: RepeatedByteSearch
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedByteSearch

## Summary

Index first byte positions when a pure function repeatedly searches one string for single-byte needles.

## Detection

A named function with two ordinary, nonreference parameters, string text followed by an array of needles, contains exactly three statements: initialize a separate local output to an empty array, iterate needles by value without a key variable, and return the output. The foreach body only appends the result of the global strpos call with exactly two ordinary positional arguments: the text parameter and current needle. Text, needle array, output and current needle names must differ. The function does not return by reference, use variadic or default parameters, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

Reference or keyed iteration, reused outputs, extra loop behavior, an explicit strpos offset, alternate return values, shadowed functions, named arguments, unpacking and partial calls are excluded. The rule does not assume arbitrary substring search is a single-byte operation.

## Report

- Range: the foreach loop.
- Severity: warning.
- Message: `Index first byte positions: O(n*m) repeated searching can become O(n+m) time for single-byte needles.`

Here n is the text byte length and m is the needle count. The position table has at most 256 entries, independent of n and m; the result list is returned output rather than auxiliary storage.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Validate that every needle is a string of exactly one byte and no needle element is a reference. An empty needle array returns an empty result without scanning the text. Otherwise scan the text once, recording the first offset of each byte using its ordinal value, then look up each needle in the original needle order. Preserve offset zero as an integer and return false for absent bytes. NUL bytes, arbitrary byte values and malformed UTF-8 are valid single-byte inputs. Unsupported needles, including empty strings, longer strings, objects and referenced cells, run the original algorithm after generated temporary references have been released. Fully qualified builtin names prevent namespace shadowing. Extra table storage and eager needle inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function positions(string $text, array $needles)
{
    $result = [];
    <warning descr="Index first byte positions: O(n*m) repeated searching can become O(n+m) time for single-byte needles.">foreach ($needles as $needle) {
        $result[] = strpos($text, $needle);
    }</warning>

    return $result;
}
```

```php
<?php

function positions(string $text, array $needles)
{
    foreach ($needles as $__custosByteSearchKey => $__custosByteSearchValue) {
        if (
            !\is_string($__custosByteSearchValue)
            || \strlen($__custosByteSearchValue) !== 1
            || \ReflectionReference::fromArrayElement($needles, $__custosByteSearchKey) !== null
        ) {
            unset(
                $__custosByteSearchKey,
                $__custosByteSearchValue,
                $__custosByteSearchOffsets,
                $__custosByteSearchLength,
                $__custosByteSearchIndex,
                $__custosByteSearchByte,
                $__custosByteSearchResult
            );
            $result = [];
            foreach ($needles as $needle) {
                $result[] = strpos($text, $needle);
            }

            return $result;
        }
    }
    unset($__custosByteSearchKey, $__custosByteSearchValue);
    if ($needles === array()) {
        return array();
    }
    $__custosByteSearchOffsets = array();
    $__custosByteSearchLength = \strlen($text);
    for ($__custosByteSearchIndex = 0; $__custosByteSearchIndex < $__custosByteSearchLength; ++$__custosByteSearchIndex) {
        $__custosByteSearchByte = \ord($text[$__custosByteSearchIndex]);
        if (!isset($__custosByteSearchOffsets[$__custosByteSearchByte])) {
            $__custosByteSearchOffsets[$__custosByteSearchByte] = $__custosByteSearchIndex;
        }
    }
    $__custosByteSearchResult = array();
    foreach ($needles as $__custosByteSearchValue) {
        $__custosByteSearchByte = \ord($__custosByteSearchValue);
        $__custosByteSearchResult[] = isset(
            $__custosByteSearchOffsets[$__custosByteSearchByte]
        ) ? $__custosByteSearchOffsets[$__custosByteSearchByte] : false;
    }

    return $__custosByteSearchResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
