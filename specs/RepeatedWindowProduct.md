---
id: RepeatedWindowProduct
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedWindowProduct

## Summary

Maintain each fixed-width window product instead of repeatedly slicing and multiplying. Repeated work can become O(n) time with O(n) auxiliary space, excluding output.

## Detection

An exact function, method or closure accepts an ordinary array and integer width, initializes an empty output list, and iterates an index from zero through global count(values) minus width, inclusive, incrementing once each iteration. Append global array_product(array_slice(values, index, width)) and return the list. Require positional arguments, distinct ordinary local roles and no additional effects. Exclude reference callables, parameters or captures, defaults, variadics, superglobals and captured algorithm-role locals.

The window body may contain exactly an assignment of the slice to a distinct local followed by appending global `array_product` of that local. Exclude other uses, aliases or captures of the slice local.

## Exceptions (no report)

- E1. Exclude altered bounds, increments, calls, operands, keyed output and user-defined builtins.

## Report

- Range: the window loop.
- Severity: warning.
- Message: `Maintain a rolling window product: repeated slicing and multiplication can become O(n) time with O(n) auxiliary space.`

The bound describes repeated work; it does not promise a universal speedup.

## Fix

None. Computing the first window's product once, then for each step dividing out the value that leaves and multiplying in the value that enters, gives linear time; zero values need a separate count of zeros in the window because they cannot be divided out. This is exact only for nonnegative integers whose products stay within the integer range, so the developer must know the inputs. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction.

## Examples

```php
<?php

function products(array $values, int $width)
{
    $out = [];
    <warning descr="Maintain a rolling window product: repeated slicing and multiplication can become O(n) time with O(n) auxiliary space.">for ($index = 0; $index <= count($values) - $width; ++$index) {
        $out[] = array_product(array_slice($values, $index, $width));
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
