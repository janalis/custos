---
id: RepeatedByteCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedByteCount

## Summary

Count byte frequencies once when a pure function repeatedly counts single-byte needles in the same string.

## Detection

A named function with two ordinary, nonreference parameters, string text followed by an array of needles, contains exactly three statements: initialize a separate local output to an empty array, iterate needles by value without a key variable, and return the output. The foreach body only appends the result of the global substr_count call with exactly two ordinary positional arguments: the text parameter and current needle. Text, needle array, output and current needle names must differ. The function does not return by reference, use variadic or default parameters, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

Reference or keyed iteration, reused outputs, extra loop behavior, explicit count offsets or lengths, alternate return values, shadowed functions, named arguments, unpacking and partial calls are excluded. The rule does not treat arbitrary substring counting as byte-frequency counting.

## Report

- Range: the foreach loop.
- Severity: warning.
- Message: `Count byte frequencies once: O(n*m) repeated counting can become O(n+m) time for single-byte needles.`

Here n is the text byte length and m is the needle count. The frequency table has at most 256 entries; the result list is returned output rather than auxiliary storage.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Validate that every needle is a string of exactly one byte and no needle element is a reference. Empty needle arrays return an empty result without scanning the text. Otherwise count text bytes by ordinal value once, then emit each needle’s integer frequency in the original needle order, using integer zero for absent bytes. NUL bytes, arbitrary byte values and malformed UTF-8 are valid byte inputs. Unsupported needles, including empty strings, longer strings, objects and referenced cells, run the original algorithm after generated temporary references are released. Preserve original empty-needle errors and multibyte substring semantics through that fallback. Fully qualified builtin names prevent namespace shadowing. Extra table storage and eager needle inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function frequencies(string $text, array $needles)
{
    $result = [];
    <warning descr="Count byte frequencies once: O(n*m) repeated counting can become O(n+m) time for single-byte needles.">foreach ($needles as $needle) {
        $result[] = substr_count($text, $needle);
    }</warning>

    return $result;
}
```

```php
<?php

function frequencies(string $text, array $needles)
{
    foreach ($needles as $__custosByteCountKey => $__custosByteCountValue) {
        if (
            !\is_string($__custosByteCountValue)
            || \strlen($__custosByteCountValue) !== 1
            || \ReflectionReference::fromArrayElement($needles, $__custosByteCountKey) !== null
        ) {
            unset(
                $__custosByteCountKey,
                $__custosByteCountValue,
                $__custosByteCountCounts,
                $__custosByteCountLength,
                $__custosByteCountIndex,
                $__custosByteCountByte,
                $__custosByteCountResult
            );
            $result = [];
            foreach ($needles as $needle) {
                $result[] = substr_count($text, $needle);
            }

            return $result;
        }
    }
    unset($__custosByteCountKey, $__custosByteCountValue);
    if ($needles === array()) {
        return array();
    }
    $__custosByteCountCounts = array();
    $__custosByteCountLength = \strlen($text);
    for ($__custosByteCountIndex = 0; $__custosByteCountIndex < $__custosByteCountLength; ++$__custosByteCountIndex) {
        $__custosByteCountByte = \ord($text[$__custosByteCountIndex]);
        if (isset($__custosByteCountCounts[$__custosByteCountByte])) {
            ++$__custosByteCountCounts[$__custosByteCountByte];
        } else {
            $__custosByteCountCounts[$__custosByteCountByte] = 1;
        }
    }
    $__custosByteCountResult = array();
    foreach ($needles as $__custosByteCountValue) {
        $__custosByteCountByte = \ord($__custosByteCountValue);
        $__custosByteCountResult[] = isset(
            $__custosByteCountCounts[$__custosByteCountByte]
        ) ? $__custosByteCountCounts[$__custosByteCountByte] : 0;
    }

    return $__custosByteCountResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
