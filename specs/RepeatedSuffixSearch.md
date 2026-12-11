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

Exclude offsets, loose equality, alternate arithmetic, custom functions, named or unpacked arguments, keyed output, references, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Test suffixes directly: replace repeated whole-string searches with suffix comparisons; preserve empty needles and binary strings.`

Direct suffix comparisons examine the needle length instead of repeatedly searching the text. Actual runtime depends on the input text and needles.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite. Validate all needle elements as nonreferenced strings, then append the global str_ends_with result for every needle. Preserve empty strings, binary bytes, needle order, duplicates, sequential output keys and the output pointer at the first entry. For unsupported types or references, release all generated temporaries before executing the original body, preserving its coercions, warnings and errors. Eager validation and extra memory require risky-fix opt-in.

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
    foreach ($needles as $__custosSuffixKey => $__custosSuffixValue) {
        if (
            !\is_string($__custosSuffixValue)
            || \ReflectionReference::fromArrayElement($needles, $__custosSuffixKey) !== null
        ) {
            unset($__custosSuffixKey, $__custosSuffixValue, $__custosSuffixResult);
            $result = [];
            foreach ($needles as $needle) {
                $result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);
            }

            return $result;
        }
    }
    unset($__custosSuffixKey, $__custosSuffixValue);
    $__custosSuffixResult = array();
    foreach ($needles as $__custosSuffixValue) {
        $__custosSuffixResult[] = \str_ends_with($text, $__custosSuffixValue);
    }

    return $__custosSuffixResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
