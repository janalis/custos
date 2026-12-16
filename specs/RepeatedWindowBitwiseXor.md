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

- E1. Exclude altered bounds, increments, calls, operands, keyed output and user-defined builtins.

## Report

- Range: the window loop.
- Severity: warning.
- Message: `Maintain a rolling window XOR: repeated slicing and XOR can become O(n) time with O(n) auxiliary space.`

The bound describes repeated work; it does not promise a universal speedup.

## Fix

None. A faster version can be written by hand for integer values: XOR the first window once, then slide it by XORing out the value that leaves and XORing in the value that enters, appending each result. This takes O(n) time instead of re-scanning every window, but it needs plain integer cells without references and a width between two and the input length. Covering every other input safely would add more code than the loop it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
