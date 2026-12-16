---
id: RepeatedSuffixSearch
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedSuffixSearch

## Summary

Test suffixes directly instead of searching the entire string for every needle.

## Detection

A function with ordinary string-text and array-needles parameters initializes an empty output list, iterates over needles, appends strict identity between strrpos(text, needle) and strlen(text) minus strlen(needle), and returns the output. The text, needles, iteration value and result are distinct ordinary variables. Iteration has no key or reference binding and contains no additional work. All calls resolve to the named global builtins with ordinary positional arguments. The search and the length subtraction may stand on either side of the strict identity. Exclude default, reference or variadic parameters and superglobals. Comments, ticks, and files containing line-number magic constants exclude the candidate. Generated source lines could otherwise change observed results in an unrelated function. Strict-types declarations are allowed.

## Exceptions (no report)

- E1. Exclude offsets, loose equality, alternate arithmetic, custom functions, named or unpacked arguments, keyed output, references, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Test suffixes directly: replace repeated whole-string searches with suffix comparisons; preserve empty needles and binary strings.`

Direct suffix comparisons examine the needle length instead of repeatedly searching the text. Actual runtime depends on the input text and needles.

## Fix

On PHP 8.0 and later, offer a risky guarded rewrite of the function body. It walks the needles once, checking each element is a nonreferenced string before appending the global str_ends_with result for it to a fresh result array. Preserve empty strings, binary bytes, needle order, duplicates, sequential output keys and the output pointer at the first entry. At the first unsupported type or reference, release the generated copy of that element and execute the original body, preserving its coercions, warnings and errors; the needles checked before it are plain strings, so nothing observable has happened yet. The partial result and extra memory require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function suffixResults(string $text, array $needles)
{
    $result = [];
    <warning descr="Test suffixes directly: replace repeated whole-string searches with suffix comparisons; preserve empty needles and binary strings.">foreach ($needles as $needle) {
        $result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);
    }</warning>

    return $result;
}
```

```php
<?php

function suffixResults(string $text, array $needles)
{
    $__custosResult = [];
    foreach ($needles as $__custosKey => $__custosValue) {
        if (!\is_string($__custosValue) || \ReflectionReference::fromArrayElement($needles, $__custosKey) !== null) {
            unset($__custosValue);
            $result = [];
            foreach ($needles as $needle) {
                $result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);
            }

            return $result;
        }
        $__custosResult[] = \str_ends_with($text, $__custosValue);
    }

    return $__custosResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
