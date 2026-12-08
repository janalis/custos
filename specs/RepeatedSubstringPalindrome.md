---
id: RepeatedSubstringPalindrome
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedSubstringPalindrome

## Summary

Index odd and even byte-palindrome radii once instead of copying and reversing each queried substring. Repeated O(q*w) work can become O(n+q) time with O(n) auxiliary space, excluding output.

## Detection

A function, method or closure with ordinary string-text and array-query parameters initializes an empty output list. For each query it assigns global substr(text, query[0], query[1]) to a distinct local slice, appends slice strictly identical to global strrev(slice), and returns the output. Require exact bodies, distinct ordinary locals, square-bracket indexes, ordinary positional builtin arguments and by-value iteration without key binding. Exclude reference callables and parameters, defaults, variadics, superglobals, reference captures and captured algorithm-role locals. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

Exclude loose equality, reversed comparison operands, alternate substr arguments, character or locale transformations, keyed output, extra work and unresolved or shadowed builtins.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index substring palindrome radii: repeated slicing and reversal can become O(n+q) time with O(n) auxiliary space.`

n is text byte length, q is query count and w is substring byte length. This preserves byte equality rather than Unicode-character equivalence. The bound concerns repeated work, not a universal speedup guarantee.

## Fix

On PHP 8.0 or later offer a risky guarded whole-callable rewrite. Require at least two text bytes, at least as many queries as text bytes and text length no greater than half the platform maximum integer. Validate every query as an exact nonreferenced pair containing nonnegative integer offset and length with no referenced cells. Unsupported or negative queries execute the original body after generated temporary cleanup.

Compute odd-center and even-center maximal palindrome radii with linear-time mirrored-window reuse and byte comparisons. Answer each normalized query from the matching center radius. Clamp length by remaining text bytes before adding the offset. Empty and out-of-range substrings return true. Preserve binary bytes, invalid UTF-8, empty text, repeated queries, input order, sequential output keys and output-pointer behavior. Guard index arithmetic and avoid endpoint overflow.

Reject comments, ticks, files containing line-number magic constants and observable local reference bindings. Generated locals must not collide with source cells. Additional memory and eager query validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no explicit gating. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function palindromeRanges(string $text, array $queries)
{
    $out = [];
    <warning descr="Index substring palindrome radii: repeated slicing and reversal can become O(n+q) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $slice = substr($text, $query[0], $query[1]);
        $out[] = $slice === strrev($slice);
    }</warning>

    return $out;
}
```

## Divergences

Native rule; no upstream counterpart.
