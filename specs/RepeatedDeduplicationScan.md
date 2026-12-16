---
id: RepeatedDeduplicationScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedDeduplicationScan

## Summary

Track seen values instead of scanning the growing result: O(n²) strict deduplication becomes expected O(n) with O(n) auxiliary space.

## Detection

A function with one array parameter initializes a fresh empty result array, iterates over input values, appends a value only when a direct strict in_array search of that value in the result is false, and returns the result. The input, iteration value and result are distinct ordinary variables. The loop has no key or reference binding, its body contains only that condition, and the condition has no alternative branches. The append has no key or reference operation. Parameters have no default, variadic or reference behavior. Exclude comments, ticks and superglobals. Calls must resolve to the global builtin and use exactly three ordinary positional arguments with literal true strictness.

## Exceptions (no report)

- E1. Exclude loose equality, custom functions, unpacked or named arguments, replacing rather than appending values, reference iteration, additional statements and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Track seen values: O(n²) strict deduplication becomes expected O(n) with O(n) auxiliary space; preserve first occurrence order and strict types.`

The dimension n counts input entries. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

On PHP 8.0 and later, offer a risky guarded optimization inserted ahead of the original body. When the input holds only integers or only strings, flip values into keys and read the keys back: the hash keeps each value once, at its first occurrence, and yields a fresh list of plain values with numeric keys and its pointer at the first element. A string list converts every key back to a string, because numeric string keys become integers. Any other input, including mixed integer and string lists, runs the original body unchanged, which keeps strict identity between an integer and a numeric string. Extra memory and eager validation require explicit risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function uniqueCodes(array $codes)
{
    $result = [];
    <warning descr="Track seen values: O(n²) strict deduplication becomes expected O(n) with O(n) auxiliary space; preserve first occurrence order and strict types.">foreach ($codes as $code) {
        if (!in_array($code, $result, true)) {
            $result[] = $code;
        }
    }</warning>

    return $result;
}
```

```php
<?php

function uniqueCodes(array $codes)
{
    $__custosInts = \array_filter($codes, '\is_int') === $codes;
    if ($__custosInts || \array_filter($codes, '\is_string') === $codes) {
        $__custosResult = \array_keys(\array_flip($codes));

        return $__custosInts ? $__custosResult : \array_map('\strval', $__custosResult);
    }
    $result = [];
    foreach ($codes as $code) {
        if (!in_array($code, $result, true)) {
            $result[] = $code;
        }
    }

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
