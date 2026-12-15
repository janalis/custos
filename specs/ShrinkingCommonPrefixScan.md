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

- E1. Other bodies, reference iteration, shared roles, different comparisons, offsets, lengths, unresolved or shadowed builtins and additional effects are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire foreach loop.
- Severity: warning.
- Message: `Compare prefix bytes directly: repeated searching and trimming can become O(T+n) time with O(P) temporary space.`

Here T is the total byte length of the input strings, n is the row count and P is the initial prefix byte length. The cost claim applies to validated string inputs and cached native byte lengths.

## Fix

No quick-fix. A faster version can be written by hand: keep the prefix length, compare each string with the prefix byte by byte up to the shorter of the two lengths, and cut the prefix once at the first difference. This bounds the work by the total input bytes instead of re-searching after every one-byte trim, but it is only equivalent for a plain list of strings without references, since other values are converted by the original calls. Guarding those inputs automatically would add more code than the loop it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no gating.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
