---
id: RepeatedRangeBitwiseAnd
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeBitwiseAnd

## Summary

Answer repeated slice bitwise-AND queries through an indexed sparse table. Repeated scanning can become O(n log n + q) time with O(n log n) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a mask to global PHP_INT_MAX, iterate the global array_slice(values, query[0], query[1]) result, apply mask &= value, append the mask, and finally return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters or captures, defaults, variadics, superglobals, and captured algorithm-role locals.

The range slice may be assigned to a distinct local immediately before or after the mask initializer. Only the adjacent inner traversal may consume that local; capture, aliasing, or other use is excluded.

## Exceptions (no report)

Exclude altered operators, operands, bounds, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range bitwise AND: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Fully validate all value cells as nonreferenced, nonnegative native integers and all query cells as nonreferenced exact two-element arrays with keys 0 and 1 containing nonreferenced nonnegative native integers. Otherwise run the original body after temporary cleanup.

Normalize values in iteration order and construct powers-of-two interval AND values and integer floor logarithms. Answer each nonempty query with two possibly overlapping indexed blocks. Clamp length against the remaining input before adding offsets. Zero length and out-of-range offsets yield PHP_INT_MAX. Check table-size, doubling and index arithmetic before indexed processing; unsupported sizes retain the original implementation. Preserve query order, sequential output keys and input pointer state. Negative offsets or lengths and unsupported values preserve native coercions, warnings, errors and side effects through fallback.

Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function rangeMasks(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range bitwise AND: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space.">foreach ($queries as $query) {
        $mask = PHP_INT_MAX;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            $mask &= $value;
        }
        $out[] = $mask;
    }</warning>

    return $out;
}
```

```php
<?php

function rangeMasks(array $values, array $queries)
{
    $__custosRangeAndCount = \count($values);
    if (
        $__custosRangeAndCount < 2
        || $__custosRangeAndCount > \intdiv(\PHP_INT_MAX, 2)
        || \count($queries) < $__custosRangeAndCount
    ) {
        unset(
            $__custosRangeAndCount,
            $__custosRangeAndKey,
            $__custosRangeAndValue,
            $__custosRangeAndQuery,
            $__custosRangeAndValues,
            $__custosRangeAndLogs,
            $__custosRangeAndPowers,
            $__custosRangeAndTable,
            $__custosRangeAndPosition,
            $__custosRangeAndHalf,
            $__custosRangeAndWidth,
            $__custosRangeAndLevel,
            $__custosRangeAndLimit,
            $__custosRangeAndCells,
            $__custosRangeAndRow,
            $__custosRangeAndOffset,
            $__custosRangeAndLength,
            $__custosRangeAndResult
        );
        $out = [];
        foreach ($queries as $query) {
            $mask = PHP_INT_MAX;
            foreach (array_slice($values, $query[0], $query[1]) as $value) {
                $mask &= $value;
            }
            $out[] = $mask;
        }

        return $out;
    }
    foreach ($values as $__custosRangeAndKey => $__custosRangeAndValue) {
        if (
            !\is_int($__custosRangeAndValue)
            || $__custosRangeAndValue < 0
            || \ReflectionReference::fromArrayElement($values, $__custosRangeAndKey) !== null
        ) {
            unset(
                $__custosRangeAndCount,
                $__custosRangeAndKey,
                $__custosRangeAndValue,
                $__custosRangeAndQuery,
                $__custosRangeAndValues,
                $__custosRangeAndLogs,
                $__custosRangeAndPowers,
                $__custosRangeAndTable,
                $__custosRangeAndPosition,
                $__custosRangeAndHalf,
                $__custosRangeAndWidth,
                $__custosRangeAndLevel,
                $__custosRangeAndLimit,
                $__custosRangeAndCells,
                $__custosRangeAndRow,
                $__custosRangeAndOffset,
                $__custosRangeAndLength,
                $__custosRangeAndResult
            );
            $out = [];
            foreach ($queries as $query) {
                $mask = PHP_INT_MAX;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    $mask &= $value;
                }
                $out[] = $mask;
            }

            return $out;
        }
    }
    foreach ($queries as $__custosRangeAndKey => $__custosRangeAndQuery) {
        if (
            !\is_array($__custosRangeAndQuery)
            || \count($__custosRangeAndQuery) !== 2
            || !\array_key_exists(0, $__custosRangeAndQuery)
            || !\array_key_exists(1, $__custosRangeAndQuery)
            || !\is_int($__custosRangeAndQuery[0])
            || !\is_int($__custosRangeAndQuery[1])
            || $__custosRangeAndQuery[0] < 0
            || $__custosRangeAndQuery[1] < 0
            || \ReflectionReference::fromArrayElement($queries, $__custosRangeAndKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeAndQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeAndQuery, 1) !== null
        ) {
            unset(
                $__custosRangeAndCount,
                $__custosRangeAndKey,
                $__custosRangeAndValue,
                $__custosRangeAndQuery,
                $__custosRangeAndValues,
                $__custosRangeAndLogs,
                $__custosRangeAndPowers,
                $__custosRangeAndTable,
                $__custosRangeAndPosition,
                $__custosRangeAndHalf,
                $__custosRangeAndWidth,
                $__custosRangeAndLevel,
                $__custosRangeAndLimit,
                $__custosRangeAndCells,
                $__custosRangeAndRow,
                $__custosRangeAndOffset,
                $__custosRangeAndLength,
                $__custosRangeAndResult
            );
            $out = [];
            foreach ($queries as $query) {
                $mask = PHP_INT_MAX;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    $mask &= $value;
                }
                $out[] = $mask;
            }

            return $out;
        }
    }
    $__custosRangeAndValues = \array_values($values);
    $__custosRangeAndTable = array($__custosRangeAndValues);
    $__custosRangeAndPowers = array(1);
    $__custosRangeAndLogs = array(0, 0);
    for ($__custosRangeAndPosition = 2; $__custosRangeAndPosition <= $__custosRangeAndCount; $__custosRangeAndPosition++) {
        $__custosRangeAndLogs[$__custosRangeAndPosition] = $__custosRangeAndLogs[\intdiv(
            $__custosRangeAndPosition,
            2
        )] + 1;
    }
    $__custosRangeAndHalf = 1;
    $__custosRangeAndLevel = 1;
    $__custosRangeAndCells = $__custosRangeAndCount;
    while ($__custosRangeAndHalf <= \intdiv($__custosRangeAndCount, 2)) {
        $__custosRangeAndWidth = $__custosRangeAndHalf * 2;
        $__custosRangeAndLimit = $__custosRangeAndCount - $__custosRangeAndWidth + 1;
        if ($__custosRangeAndCells > \PHP_INT_MAX - $__custosRangeAndLimit) {
            unset(
                $__custosRangeAndCount,
                $__custosRangeAndKey,
                $__custosRangeAndValue,
                $__custosRangeAndQuery,
                $__custosRangeAndValues,
                $__custosRangeAndLogs,
                $__custosRangeAndPowers,
                $__custosRangeAndTable,
                $__custosRangeAndPosition,
                $__custosRangeAndHalf,
                $__custosRangeAndWidth,
                $__custosRangeAndLevel,
                $__custosRangeAndLimit,
                $__custosRangeAndCells,
                $__custosRangeAndRow,
                $__custosRangeAndOffset,
                $__custosRangeAndLength,
                $__custosRangeAndResult
            );
            $out = [];
            foreach ($queries as $query) {
                $mask = PHP_INT_MAX;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    $mask &= $value;
                }
                $out[] = $mask;
            }

            return $out;
        }
        $__custosRangeAndCells += $__custosRangeAndLimit;
        $__custosRangeAndRow = array();
        for ($__custosRangeAndPosition = 0; $__custosRangeAndPosition < $__custosRangeAndLimit; $__custosRangeAndPosition++) {
            $__custosRangeAndRow[$__custosRangeAndPosition] = $__custosRangeAndTable[$__custosRangeAndLevel - 1][$__custosRangeAndPosition] & $__custosRangeAndTable[$__custosRangeAndLevel - 1][$__custosRangeAndPosition + $__custosRangeAndHalf];
        }
        $__custosRangeAndTable[$__custosRangeAndLevel] = $__custosRangeAndRow;
        $__custosRangeAndPowers[$__custosRangeAndLevel] = $__custosRangeAndWidth;
        $__custosRangeAndLevel++;
        $__custosRangeAndHalf = $__custosRangeAndWidth;
    }
    $__custosRangeAndResult = array();
    foreach ($queries as $__custosRangeAndQuery) {
        $__custosRangeAndOffset = $__custosRangeAndQuery[0];
        $__custosRangeAndLength = $__custosRangeAndQuery[1];
        if ($__custosRangeAndOffset >= $__custosRangeAndCount || $__custosRangeAndLength === 0) {
            $__custosRangeAndResult[] = \PHP_INT_MAX;
            continue;
        }
        if ($__custosRangeAndLength > $__custosRangeAndCount - $__custosRangeAndOffset) {
            $__custosRangeAndLength = $__custosRangeAndCount - $__custosRangeAndOffset;
        }
        $__custosRangeAndLevel = $__custosRangeAndLogs[$__custosRangeAndLength];
        $__custosRangeAndWidth = $__custosRangeAndPowers[$__custosRangeAndLevel];
        $__custosRangeAndResult[] = $__custosRangeAndTable[$__custosRangeAndLevel][$__custosRangeAndOffset] & $__custosRangeAndTable[$__custosRangeAndLevel][$__custosRangeAndOffset + $__custosRangeAndLength - $__custosRangeAndWidth];
    }

    return $__custosRangeAndResult;
}
```

## Divergences

Native rule; no upstream counterpart.
