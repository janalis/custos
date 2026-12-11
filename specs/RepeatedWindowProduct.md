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

Exclude altered bounds, increments, calls, operands, keyed output and user-defined builtins.

## Report

- Range: the window loop.
- Severity: warning.
- Message: `Maintain a rolling window product: repeated slicing and multiplication can become O(n) time with O(n) auxiliary space.`

The bound describes repeated work; it does not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. A positive width larger than the input yields an empty list. Otherwise require at least two values and width between two and the input length. Fully validate all cells as nonreferenced nonnegative native integers. Check that the product of every nonzero input value fits the native integer maximum, using division before multiplication. Normalize values in iteration order, retain a count of window zeros and multiply only nonzero cells. Remove an outgoing nonzero value by exact integer division before multiplying an incoming nonzero value. Emit integer zero when the window contains zeros; otherwise emit its integer product. Preserve sequential output keys and input pointer state. Check slot and index arithmetic.

For other widths, unsupported cells, references or overflowing products, execute the original body after temporary cleanup, preserving native coercions, warnings, errors, floating results and side effects. Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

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

```php
<?php

function products(array $values, int $width)
{
    $__custosWindowProductCount = \count($values);
    if ($width > 0 && $width > $__custosWindowProductCount) {
        return array();
    }
    if ($__custosWindowProductCount < 2 || $__custosWindowProductCount === \PHP_INT_MAX || $width < 2) {
        unset(
            $__custosWindowProductCount,
            $__custosWindowProductValues,
            $__custosWindowProductKey,
            $__custosWindowProductValue,
            $__custosWindowProductGlobal,
            $__custosWindowProductProduct,
            $__custosWindowProductZeros,
            $__custosWindowProductIndex,
            $__custosWindowProductOutgoing,
            $__custosWindowProductIncoming,
            $__custosWindowProductResult
        );
        $out = [];
        for ($index = 0; $index <= count($values) - $width; ++$index) {
            $out[] = array_product(array_slice($values, $index, $width));
        }

        return $out;
    }
    $__custosWindowProductGlobal = 1;
    foreach ($values as $__custosWindowProductKey => $__custosWindowProductValue) {
        if (
            !\is_int($__custosWindowProductValue)
            || $__custosWindowProductValue < 0
            || \ReflectionReference::fromArrayElement($values, $__custosWindowProductKey) !== null
        ) {
            unset(
                $__custosWindowProductCount,
                $__custosWindowProductValues,
                $__custosWindowProductKey,
                $__custosWindowProductValue,
                $__custosWindowProductGlobal,
                $__custosWindowProductProduct,
                $__custosWindowProductZeros,
                $__custosWindowProductIndex,
                $__custosWindowProductOutgoing,
                $__custosWindowProductIncoming,
                $__custosWindowProductResult
            );
            $out = [];
            for ($index = 0; $index <= count($values) - $width; ++$index) {
                $out[] = array_product(array_slice($values, $index, $width));
            }

            return $out;
        }
        if ($__custosWindowProductValue !== 0) {
            if ($__custosWindowProductGlobal > \intdiv(\PHP_INT_MAX, $__custosWindowProductValue)) {
                unset(
                    $__custosWindowProductCount,
                    $__custosWindowProductValues,
                    $__custosWindowProductKey,
                    $__custosWindowProductValue,
                    $__custosWindowProductGlobal,
                    $__custosWindowProductProduct,
                    $__custosWindowProductZeros,
                    $__custosWindowProductIndex,
                    $__custosWindowProductOutgoing,
                    $__custosWindowProductIncoming,
                    $__custosWindowProductResult
                );
                $out = [];
                for ($index = 0; $index <= count($values) - $width; ++$index) {
                    $out[] = array_product(array_slice($values, $index, $width));
                }

                return $out;
            }
            $__custosWindowProductGlobal *= $__custosWindowProductValue;
        }
    }
    $__custosWindowProductValues = \array_values($values);
    $__custosWindowProductProduct = 1;
    $__custosWindowProductZeros = 0;
    for ($__custosWindowProductIndex = 0; $__custosWindowProductIndex < $width; $__custosWindowProductIndex++) {
        if ($__custosWindowProductValues[$__custosWindowProductIndex] === 0) {
            $__custosWindowProductZeros++;
        } else {
            $__custosWindowProductProduct *= $__custosWindowProductValues[$__custosWindowProductIndex];
        }
    }
    $__custosWindowProductResult = array($__custosWindowProductZeros > 0 ? 0 : $__custosWindowProductProduct);
    for ($__custosWindowProductIndex = $width; $__custosWindowProductIndex < $__custosWindowProductCount; $__custosWindowProductIndex++) {
        $__custosWindowProductOutgoing = $__custosWindowProductValues[$__custosWindowProductIndex - $width];
        if ($__custosWindowProductOutgoing === 0) {
            $__custosWindowProductZeros--;
        } else {
            $__custosWindowProductProduct = \intdiv($__custosWindowProductProduct, $__custosWindowProductOutgoing);
        }
        $__custosWindowProductIncoming = $__custosWindowProductValues[$__custosWindowProductIndex];
        if ($__custosWindowProductIncoming === 0) {
            $__custosWindowProductZeros++;
        } else {
            $__custosWindowProductProduct *= $__custosWindowProductIncoming;
        }
        $__custosWindowProductResult[] = $__custosWindowProductZeros > 0 ? 0 : $__custosWindowProductProduct;
    }

    return $__custosWindowProductResult;
}
```

## Divergences

Native rule; no upstream counterpart.
