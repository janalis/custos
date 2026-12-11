---
id: RepeatedWindowBitwiseXor
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedWindowBitwiseXor

## Summary

Maintain each fixed-width window XOR instead of repeatedly slicing and scanning. Repeated work can become O(n) time with O(n) auxiliary space, excluding output.

## Detection

An exact function, method or closure accepts an ordinary array and integer width, initializes an empty output list, and iterates an index from zero through global count(values) minus width, inclusive, incrementing once each iteration. For each window initialize a mask to integer zero, traverse global array_slice(values, index, width), XOR each value into the mask, append the mask, and finally return the list. Require positional arguments, distinct ordinary local roles and no additional effects. Exclude reference callables, parameters or captures, defaults, variadics, superglobals and captured algorithm-role locals.

## Exceptions (no report)

Exclude altered bounds, increments, calls, operands, keyed output and user-defined builtins.

## Report

- Range: the window loop.
- Severity: warning.
- Message: `Maintain a rolling window XOR: repeated slicing and XOR can become O(n) time with O(n) auxiliary space.`

The bound describes repeated work; it does not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. A positive width larger than the input yields an empty list. Otherwise require at least two values and width between two and the input length. Fully validate all cells as nonreferenced native integers, including negative values. Normalize values in iteration order and XOR the first window. Slide each subsequent window by XORing out the outgoing value and XORing in the incoming value. Preserve sequential output keys and input pointer state. Check slot and index arithmetic.

For other widths, unsupported cells or references, execute the original body after temporary cleanup, preserving native coercions, warnings, errors and side effects. Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function windowXors(array $values, int $width)
{
    $out = [];
    <warning descr="Maintain a rolling window XOR: repeated slicing and XOR can become O(n) time with O(n) auxiliary space.">for ($index = 0; $index <= count($values) - $width; ++$index) {
        $mask = 0;
        foreach (array_slice($values, $index, $width) as $value) {
            $mask ^= $value;
        }
        $out[] = $mask;
    }</warning>

    return $out;
}
```

```php
<?php

function windowXors(array $values, int $width)
{
    $__custosWindowXorCount = \count($values);
    if ($width > 0 && $width > $__custosWindowXorCount) {
        return array();
    }
    if ($__custosWindowXorCount < 2 || $__custosWindowXorCount === \PHP_INT_MAX || $width < 2) {
        unset(
            $__custosWindowXorCount,
            $__custosWindowXorValues,
            $__custosWindowXorKey,
            $__custosWindowXorValue,
            $__custosWindowXorMask,
            $__custosWindowXorIndex,
            $__custosWindowXorResult
        );
        $out = [];
        for ($index = 0; $index <= count($values) - $width; ++$index) {
            $mask = 0;
            foreach (array_slice($values, $index, $width) as $value) {
                $mask ^= $value;
            }
            $out[] = $mask;
        }

        return $out;
    }
    foreach ($values as $__custosWindowXorKey => $__custosWindowXorValue) {
        if (
            !\is_int($__custosWindowXorValue)
            || \ReflectionReference::fromArrayElement($values, $__custosWindowXorKey) !== null
        ) {
            unset(
                $__custosWindowXorCount,
                $__custosWindowXorValues,
                $__custosWindowXorKey,
                $__custosWindowXorValue,
                $__custosWindowXorMask,
                $__custosWindowXorIndex,
                $__custosWindowXorResult
            );
            $out = [];
            for ($index = 0; $index <= count($values) - $width; ++$index) {
                $mask = 0;
                foreach (array_slice($values, $index, $width) as $value) {
                    $mask ^= $value;
                }
                $out[] = $mask;
            }

            return $out;
        }
    }
    $__custosWindowXorValues = \array_values($values);
    $__custosWindowXorMask = 0;
    for ($__custosWindowXorIndex = 0; $__custosWindowXorIndex < $width; $__custosWindowXorIndex++) {
        $__custosWindowXorMask ^= $__custosWindowXorValues[$__custosWindowXorIndex];
    }
    $__custosWindowXorResult = array($__custosWindowXorMask);
    for ($__custosWindowXorIndex = $width; $__custosWindowXorIndex < $__custosWindowXorCount; $__custosWindowXorIndex++) {
        $__custosWindowXorMask ^= $__custosWindowXorValues[$__custosWindowXorIndex - $width];
        $__custosWindowXorMask ^= $__custosWindowXorValues[$__custosWindowXorIndex];
        $__custosWindowXorResult[] = $__custosWindowXorMask;
    }

    return $__custosWindowXorResult;
}
```

## Divergences

Native rule; no upstream counterpart.
