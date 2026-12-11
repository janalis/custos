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

Exclude loose equality, custom functions, unpacked or named arguments, replacing rather than appending values, reference iteration, additional statements and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Track seen values: O(n²) strict deduplication becomes expected O(n) with O(n) auxiliary space; preserve first occurrence order and strict types.`

The dimension n counts input entries. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite. Accept integer and string values without referenced input elements. Type-prefixed keys preserve strict identity, including integer versus numeric-string distinctions. Append the first occurrence of every value to a fresh output list in input order, preserving numeric output keys and a pointer at the first element. For unsupported input, release every generated temporary before executing the original body. Extra memory and eager validation require explicit risky-fix opt-in.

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
    $__custosDeduplicationSeen = array();
    $__custosDeduplicationResult = array();
    foreach ($codes as $__custosDeduplicationKey => $__custosDeduplicationValue) {
        if (
            (!\is_int($__custosDeduplicationValue) && !\is_string($__custosDeduplicationValue))
            || \ReflectionReference::fromArrayElement($codes, $__custosDeduplicationKey) !== null
        ) {
            unset(
                $__custosDeduplicationSeen,
                $__custosDeduplicationResult,
                $__custosDeduplicationKey,
                $__custosDeduplicationValue,
                $__custosDeduplicationIndex
            );
            $result = [];
            foreach ($codes as $code) {
                if (!in_array($code, $result, true)) {
                    $result[] = $code;
                }
            }

            return $result;
        }
        $__custosDeduplicationIndex = (\is_int($__custosDeduplicationValue) ? 'i:' : 's:').$__custosDeduplicationValue;
        if (!isset($__custosDeduplicationSeen[$__custosDeduplicationIndex])) {
            $__custosDeduplicationSeen[$__custosDeduplicationIndex] = true;
            $__custosDeduplicationResult[] = $__custosDeduplicationValue;
        }
    }

    return $__custosDeduplicationResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
