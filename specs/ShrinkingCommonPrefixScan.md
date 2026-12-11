---
id: ShrinkingCommonPrefixScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# ShrinkingCommonPrefixScan

## Summary

Compare bounded prefix bytes directly instead of repeatedly searching and removing one byte. Repeated trimming alone can copy a quadratic number of prefix bytes; direct comparisons can bound work by total input bytes plus row count.

## Detection

The complete function has one ordinary array parameter without a reference, default or variadic binding and does not return by reference. Its only statements assign input element zero to a separate prefix variable, traverse the input by value with a plain string variable and no key binding, and return the prefix.

The foreach body contains only a while loop. Its condition compares the global strpos of the current string and prefix strictly against decimal integer zero, in either operand order, continuing when they are not identical. Its body only assigns the global substr of the prefix at decimal integer offset zero and unary-minus decimal integer length one back to the prefix. Calls have exact positional arguments with no names, references or unpacking.

Input, prefix and current-string variables are distinct ordinary cells, not superglobals or the reserved this variable. The initial input offset uses square brackets and decimal integer zero.

## Exceptions (no report)

Other bodies, reference iteration, shared roles, different comparisons, offsets, lengths, unresolved or shadowed builtins and additional effects are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire foreach loop.
- Severity: warning.
- Message: `Compare prefix bytes directly: repeated searching and trimming can become O(T+n) time with O(P) temporary space.`

Here T is the total byte length of the input strings, n is the row count and P is the initial prefix byte length. The cost claim applies to validated string inputs and cached native byte lengths.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. Empty input uses the original body, retaining its missing-element warning and original return value. Otherwise validate the complete input before comparing: keys form the insertion-ordered integer list zero through n-1, every value is a string and no cell is referenced. Check references with the builtin reflection facility.

Start from the first string. For each string, compare bytes only up to the smaller of its length and the current prefix length. Truncate the prefix at most once per string, at the first differing byte or the shorter string's end. An empty prefix may return immediately only after complete input validation, so unsupported later values still take the original path. Preserve NUL bytes, invalid encodings and partial multibyte prefixes; do not perform character or grapheme iteration.

Non-list keys, coercing values, referenced cells and unsupported inputs execute the original body after releasing generated temporaries. Preserve original casts, callbacks, warnings, errors, return types and object destruction order. Generated locals do not collide with the original function. Changed evaluation timing and temporary storage require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function common_prefix(array $strings)
{
    $prefix = $strings[0];
    <warning descr="Compare prefix bytes directly: repeated searching and trimming can become O(T+n) time with O(P) temporary space.">foreach ($strings as $string) {
        while (0 !== strpos($string, $prefix)) {
            $prefix = substr($prefix, 0, -1);
        }
    }</warning>

    return $prefix;
}
```

```php
<?php

function common_prefix(array $strings)
{
    if ($strings === array()) {
        unset(
            $__custosCommonPrefixPosition,
            $__custosCommonPrefixKey,
            $__custosCommonPrefixValue,
            $__custosCommonPrefixPrefix,
            $__custosCommonPrefixLength,
            $__custosCommonPrefixLimit,
            $__custosCommonPrefixIndex
        );
        $prefix = $strings[0];
        foreach ($strings as $string) {
            while (0 !== strpos($string, $prefix)) {
                $prefix = substr($prefix, 0, -1);
            }
        }

        return $prefix;
    }
    $__custosCommonPrefixPosition = 0;
    foreach ($strings as $__custosCommonPrefixKey => $__custosCommonPrefixValue) {
        if (
            $__custosCommonPrefixKey !== $__custosCommonPrefixPosition
            || !\is_string($__custosCommonPrefixValue)
            || \ReflectionReference::fromArrayElement($strings, $__custosCommonPrefixKey) !== null
        ) {
            unset(
                $__custosCommonPrefixPosition,
                $__custosCommonPrefixKey,
                $__custosCommonPrefixValue,
                $__custosCommonPrefixPrefix,
                $__custosCommonPrefixLength,
                $__custosCommonPrefixLimit,
                $__custosCommonPrefixIndex
            );
            $prefix = $strings[0];
            foreach ($strings as $string) {
                while (0 !== strpos($string, $prefix)) {
                    $prefix = substr($prefix, 0, -1);
                }
            }

            return $prefix;
        }
        $__custosCommonPrefixPosition++;
    }
    $__custosCommonPrefixPrefix = $strings[0];
    $__custosCommonPrefixLength = \strlen($__custosCommonPrefixPrefix);
    foreach ($strings as $__custosCommonPrefixValue) {
        $__custosCommonPrefixLimit = \strlen($__custosCommonPrefixValue);
        if ($__custosCommonPrefixLimit > $__custosCommonPrefixLength) {
            $__custosCommonPrefixLimit = $__custosCommonPrefixLength;
        }
        $__custosCommonPrefixIndex = 0;
        while (
            $__custosCommonPrefixIndex < $__custosCommonPrefixLimit
            && $__custosCommonPrefixPrefix[$__custosCommonPrefixIndex] === $__custosCommonPrefixValue[$__custosCommonPrefixIndex]
        ) {
            $__custosCommonPrefixIndex++;
        }
        if ($__custosCommonPrefixIndex < $__custosCommonPrefixLength) {
            $__custosCommonPrefixPrefix = \substr($__custosCommonPrefixPrefix, 0, $__custosCommonPrefixIndex);
            $__custosCommonPrefixLength = $__custosCommonPrefixIndex;
        }
        if ($__custosCommonPrefixLength === 0) {
            return $__custosCommonPrefixPrefix;
        }
    }

    return $__custosCommonPrefixPrefix;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
