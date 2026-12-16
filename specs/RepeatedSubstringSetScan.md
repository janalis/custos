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

All parameters, output and iteration locals must have distinct ordinary names.

## Exceptions (no report)

- E1. References, defaults, variadics, iteration keys, extra statements, alternate control flow, comments, dynamic names and unresolved or shadowed builtins are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files with an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer foreach statement.
- Severity: warning.
- Message: `Index substring bytes once: repeated substring-set scans can become O(B+T) expected time with O(B) auxiliary space.`

B includes one plus every pattern byte length. T includes one plus every text byte length. These per-entry terms account for empty strings.

## Fix

None. An Aho–Corasick automaton built once from the patterns, with failure links and a transition per byte, lets each text be scanned in a single left-to-right pass that stops at the first terminal state, for O(B+T) time and memory proportional to the pattern bytes times the byte alphabet. It assumes every entry of both arrays is a string and pays off only when both lists are large enough to amortize construction. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
