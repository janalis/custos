---
id: RepeatedRangeProduct
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeProduct

## Summary

Answer repeated slice products with prefix products and zero counts. Repeated multiplication can become O(n + q) time with O(n) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list, iterates queries, appends the global array_product(array_slice(values, query[0], query[1])) result, and returns the list. Require positional arguments, distinct ordinary local roles and an unkeyed by-value loop without additional effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals.

The query body may contain exactly an assignment of the range slice to a distinct local followed immediately by appending the global `array_product` of that local. The slice local must have no other use or capture.

## Exceptions (no report)

Exclude altered calls, bounds or operands, keyed output, extra statements and user-defined builtins.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index range products: repeated slice multiplication can become O(n + q) time with O(n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Fully validate all value cells as nonreferenced nonnegative native integers. Require each query cell to be a nonreferenced exact array with keys 0 and 1 containing nonreferenced nonnegative native integer offset and length. Check prefix-table size before allocation.

Build cumulative zero counts and cumulative products omitting zeros. Before each multiplication require that the entire nonzero product remains within the native integer maximum, using division before multiplication. Empty slices yield integer one, slices containing zeros yield integer zero, and other slices use exact integer division of bounding prefix products. Clamp length against the remaining input before offset addition. Preserve query order, sequential output keys and input pointer state.

For negative, floating, reference, malformed or overflowing inputs, run the original body after temporary cleanup, preserving native coercions, warnings, errors, floating results and side effects. Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function rangeProducts(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range products: repeated slice multiplication can become O(n + q) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $out[] = array_product(array_slice($values, $query[0], $query[1]));
    }</warning>

    return $out;
}
```

```php
<?php

function rangeProducts(array $values, array $queries)
{
    $__custosRangeProductCount = \count($values);
    if (
        $__custosRangeProductCount < 2
        || $__custosRangeProductCount === \PHP_INT_MAX
        || \count($queries) < $__custosRangeProductCount
    ) {
        unset(
            $__custosRangeProductCount,
            $__custosRangeProductKey,
            $__custosRangeProductValue,
            $__custosRangeProductQuery,
            $__custosRangeProductProducts,
            $__custosRangeProductZeros,
            $__custosRangeProductProduct,
            $__custosRangeProductZeroCount,
            $__custosRangeProductOffset,
            $__custosRangeProductLength,
            $__custosRangeProductEnd,
            $__custosRangeProductResult
        );
        $out = [];
        foreach ($queries as $query) {
            $out[] = array_product(array_slice($values, $query[0], $query[1]));
        }

        return $out;
    }
    foreach ($values as $__custosRangeProductKey => $__custosRangeProductValue) {
        if (
            !\is_int($__custosRangeProductValue)
            || $__custosRangeProductValue < 0
            || \ReflectionReference::fromArrayElement($values, $__custosRangeProductKey) !== null
        ) {
            unset(
                $__custosRangeProductCount,
                $__custosRangeProductKey,
                $__custosRangeProductValue,
                $__custosRangeProductQuery,
                $__custosRangeProductProducts,
                $__custosRangeProductZeros,
                $__custosRangeProductProduct,
                $__custosRangeProductZeroCount,
                $__custosRangeProductOffset,
                $__custosRangeProductLength,
                $__custosRangeProductEnd,
                $__custosRangeProductResult
            );
            $out = [];
            foreach ($queries as $query) {
                $out[] = array_product(array_slice($values, $query[0], $query[1]));
            }

            return $out;
        }
    }
    foreach ($queries as $__custosRangeProductKey => $__custosRangeProductQuery) {
        if (
            !\is_array($__custosRangeProductQuery)
            || \count($__custosRangeProductQuery) !== 2
            || !\array_key_exists(0, $__custosRangeProductQuery)
            || !\array_key_exists(1, $__custosRangeProductQuery)
            || !\is_int($__custosRangeProductQuery[0])
            || !\is_int($__custosRangeProductQuery[1])
            || $__custosRangeProductQuery[0] < 0
            || $__custosRangeProductQuery[1] < 0
            || \ReflectionReference::fromArrayElement($queries, $__custosRangeProductKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeProductQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeProductQuery, 1) !== null
        ) {
            unset(
                $__custosRangeProductCount,
                $__custosRangeProductKey,
                $__custosRangeProductValue,
                $__custosRangeProductQuery,
                $__custosRangeProductProducts,
                $__custosRangeProductZeros,
                $__custosRangeProductProduct,
                $__custosRangeProductZeroCount,
                $__custosRangeProductOffset,
                $__custosRangeProductLength,
                $__custosRangeProductEnd,
                $__custosRangeProductResult
            );
            $out = [];
            foreach ($queries as $query) {
                $out[] = array_product(array_slice($values, $query[0], $query[1]));
            }

            return $out;
        }
    }
    $__custosRangeProductProducts = array(1);
    $__custosRangeProductZeros = array(0);
    $__custosRangeProductProduct = 1;
    $__custosRangeProductZeroCount = 0;
    foreach ($values as $__custosRangeProductValue) {
        if ($__custosRangeProductValue === 0) {
            $__custosRangeProductZeroCount++;
        } else {
            if ($__custosRangeProductProduct > \intdiv(\PHP_INT_MAX, $__custosRangeProductValue)) {
                unset(
                    $__custosRangeProductCount,
                    $__custosRangeProductKey,
                    $__custosRangeProductValue,
                    $__custosRangeProductQuery,
                    $__custosRangeProductProducts,
                    $__custosRangeProductZeros,
                    $__custosRangeProductProduct,
                    $__custosRangeProductZeroCount,
                    $__custosRangeProductOffset,
                    $__custosRangeProductLength,
                    $__custosRangeProductEnd,
                    $__custosRangeProductResult
                );
                $out = [];
                foreach ($queries as $query) {
                    $out[] = array_product(array_slice($values, $query[0], $query[1]));
                }

                return $out;
            }
            $__custosRangeProductProduct *= $__custosRangeProductValue;
        }
        $__custosRangeProductProducts[] = $__custosRangeProductProduct;
        $__custosRangeProductZeros[] = $__custosRangeProductZeroCount;
    }
    $__custosRangeProductResult = array();
    foreach ($queries as $__custosRangeProductQuery) {
        $__custosRangeProductOffset = $__custosRangeProductQuery[0];
        $__custosRangeProductLength = $__custosRangeProductQuery[1];
        if ($__custosRangeProductOffset >= $__custosRangeProductCount || $__custosRangeProductLength === 0) {
            $__custosRangeProductResult[] = 1;
            continue;
        }
        if ($__custosRangeProductLength > $__custosRangeProductCount - $__custosRangeProductOffset) {
            $__custosRangeProductLength = $__custosRangeProductCount - $__custosRangeProductOffset;
        }
        $__custosRangeProductEnd = $__custosRangeProductOffset + $__custosRangeProductLength;
        if ($__custosRangeProductZeros[$__custosRangeProductEnd] !== $__custosRangeProductZeros[$__custosRangeProductOffset]) {
            $__custosRangeProductResult[] = 0;
        } else {
            $__custosRangeProductResult[] = \intdiv(
                $__custosRangeProductProducts[$__custosRangeProductEnd],
                $__custosRangeProductProducts[$__custosRangeProductOffset]
            );
        }
    }

    return $__custosRangeProductResult;
}
```

## Divergences

Native rule; no upstream counterpart.
