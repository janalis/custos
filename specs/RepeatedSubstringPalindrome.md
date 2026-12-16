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

- E1. Exclude loose equality, reversed comparison operands, alternate substr arguments, character or locale transformations, keyed output, extra work and unresolved or shadowed builtins.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index substring palindrome radii: repeated slicing and reversal can become O(n+q) time with O(n) auxiliary space.`

n is text byte length, q is query count and w is substring byte length. This preserves byte equality rather than Unicode-character equivalence. The bound concerns repeated work, not a universal speedup guarantee.

## Fix

None. For queries holding non-negative integer offsets and lengths, a hand-written version can compute once, for every center of the text, the radius of the longest odd and even byte palindrome around it (Manacher's algorithm, reusing mirrored radii), then answer each clamped query by checking the radius at its middle. That takes O(n+q) time with O(n) extra memory. It is left to the developer because a safe automatic rewrite, which must validate every query and keep the original loop for the rest, would add more code than it removes.

## Options

None.

## PHP versions

No version restriction.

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

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
