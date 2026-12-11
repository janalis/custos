---
id: RepeatedSubstringAnagramQueries
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedSubstringAnagramQueries

## Summary

Answer repeated byte-anagram queries from byte-position indexes. Repeated slicing and counting can become O(n + sigma q log n) time with O(n + sigma) auxiliary space, excluding output, where sigma is the number of distinct text bytes and is at most 256.

## Detection

An exact function, method or closure with string text and array query parameters initializes an empty output list. For each query append the strict equality of global count_chars(substr(text, query[0], query[2]), 1) and count_chars(substr(text, query[1], query[2]), 1), then return the list. Require positional arguments, distinct ordinary local roles, an unkeyed by-value loop and no extra effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals. The strict identity comparison is matched with its operands in either order.

The query body may assign the left substring and then the right substring to distinct ordinary locals, followed by the strict comparison of global `count_chars` on each respective local in mode 1. Require exactly those three statements, with no other use, aliasing or capture of either substring local.

## Exceptions (no report)

Exclude loose comparisons, different modes, operands or bounds, keyed output, additional statements and user-defined builtins.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index substring byte counts: repeated anagram queries can become O(n + sigma q log n) time with O(n + sigma) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two text bytes and at least as many queries as text bytes. Fully validate query cells as nonreferenced exact arrays with keys 0, 1 and 2 containing nonreferenced nonnegative native integers. Build a sorted position list for each distinct byte in the text. Normalize each start and requested length independently, clamping before addition. Unequal actual lengths yield false and two empty slices yield true. For equal nonzero lengths compare exact counts for every distinct byte, obtaining each range count with two binary searches. Preserve byte semantics, binary data, query order and sequential output keys.

Unsupported queries or sizes run the original body after temporary cleanup, retaining native coercions, warnings, errors and side effects. Check slot and index arithmetic. Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function anagramQueries(string $text, array $queries)
{
    $out = [];
    <warning descr="Index substring byte counts: repeated anagram queries can become O(n + sigma q log n) time with O(n + sigma) auxiliary space.">foreach ($queries as $query) {
        $out[] = count_chars(substr($text, $query[0], $query[2]), 1)
            === count_chars(substr($text, $query[1], $query[2]), 1);
    }</warning>

    return $out;
}
```

```php
<?php

function anagramQueries(string $text, array $queries)
{
    $__custosAnagramQueriesCount = \strlen($text);
    if (
        $__custosAnagramQueriesCount < 2
        || $__custosAnagramQueriesCount === \PHP_INT_MAX
        || \count($queries) < $__custosAnagramQueriesCount
    ) {
        unset(
            $__custosAnagramQueriesCount,
            $__custosAnagramQueriesKey,
            $__custosAnagramQueriesQuery,
            $__custosAnagramQueriesBuckets,
            $__custosAnagramQueriesPosition,
            $__custosAnagramQueriesByte,
            $__custosAnagramQueriesLower,
            $__custosAnagramQueriesItems,
            $__custosAnagramQueriesNeedle,
            $__custosAnagramQueriesLeft,
            $__custosAnagramQueriesRight,
            $__custosAnagramQueriesMiddle,
            $__custosAnagramQueriesStartA,
            $__custosAnagramQueriesStartB,
            $__custosAnagramQueriesLengthA,
            $__custosAnagramQueriesLengthB,
            $__custosAnagramQueriesEndA,
            $__custosAnagramQueriesEndB,
            $__custosAnagramQueriesEqual,
            $__custosAnagramQueriesResult
        );
        $out = [];
        foreach ($queries as $query) {
            $out[] = count_chars(substr($text, $query[0], $query[2]), 1)
                === count_chars(substr($text, $query[1], $query[2]), 1);
        }

        return $out;
    }
    foreach ($queries as $__custosAnagramQueriesKey => $__custosAnagramQueriesQuery) {
        if (
            !\is_array($__custosAnagramQueriesQuery)
            || \count($__custosAnagramQueriesQuery) !== 3
            || !\array_key_exists(0, $__custosAnagramQueriesQuery)
            || !\array_key_exists(1, $__custosAnagramQueriesQuery)
            || !\array_key_exists(2, $__custosAnagramQueriesQuery)
            || !\is_int($__custosAnagramQueriesQuery[0])
            || !\is_int($__custosAnagramQueriesQuery[1])
            || !\is_int($__custosAnagramQueriesQuery[2])
            || $__custosAnagramQueriesQuery[0] < 0
            || $__custosAnagramQueriesQuery[1] < 0
            || $__custosAnagramQueriesQuery[2] < 0
            || \ReflectionReference::fromArrayElement($queries, $__custosAnagramQueriesKey) !== null
            || \ReflectionReference::fromArrayElement($__custosAnagramQueriesQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosAnagramQueriesQuery, 1) !== null
            || \ReflectionReference::fromArrayElement($__custosAnagramQueriesQuery, 2) !== null
        ) {
            unset(
                $__custosAnagramQueriesCount,
                $__custosAnagramQueriesKey,
                $__custosAnagramQueriesQuery,
                $__custosAnagramQueriesBuckets,
                $__custosAnagramQueriesPosition,
                $__custosAnagramQueriesByte,
                $__custosAnagramQueriesLower,
                $__custosAnagramQueriesItems,
                $__custosAnagramQueriesNeedle,
                $__custosAnagramQueriesLeft,
                $__custosAnagramQueriesRight,
                $__custosAnagramQueriesMiddle,
                $__custosAnagramQueriesStartA,
                $__custosAnagramQueriesStartB,
                $__custosAnagramQueriesLengthA,
                $__custosAnagramQueriesLengthB,
                $__custosAnagramQueriesEndA,
                $__custosAnagramQueriesEndB,
                $__custosAnagramQueriesEqual,
                $__custosAnagramQueriesResult
            );
            $out = [];
            foreach ($queries as $query) {
                $out[] = count_chars(substr($text, $query[0], $query[2]), 1)
                    === count_chars(substr($text, $query[1], $query[2]), 1);
            }

            return $out;
        }
    }
    $__custosAnagramQueriesBuckets = array();
    for ($__custosAnagramQueriesPosition = 0; $__custosAnagramQueriesPosition < $__custosAnagramQueriesCount; $__custosAnagramQueriesPosition++) {
        $__custosAnagramQueriesByte = \ord($text[$__custosAnagramQueriesPosition]);
        $__custosAnagramQueriesBuckets[$__custosAnagramQueriesByte][] = $__custosAnagramQueriesPosition;
    }
    $__custosAnagramQueriesLower = static function (
        array $__custosAnagramQueriesItems,
        int $__custosAnagramQueriesNeedle
    ) {
        $__custosAnagramQueriesLeft = 0;
        $__custosAnagramQueriesRight = \count($__custosAnagramQueriesItems);
        while ($__custosAnagramQueriesLeft < $__custosAnagramQueriesRight) {
            $__custosAnagramQueriesMiddle = $__custosAnagramQueriesLeft + \intdiv(
                $__custosAnagramQueriesRight - $__custosAnagramQueriesLeft,
                2
            );
            if ($__custosAnagramQueriesItems[$__custosAnagramQueriesMiddle] < $__custosAnagramQueriesNeedle) {
                $__custosAnagramQueriesLeft = $__custosAnagramQueriesMiddle + 1;
            } else {
                $__custosAnagramQueriesRight = $__custosAnagramQueriesMiddle;
            }
        }

        return $__custosAnagramQueriesLeft;
    };
    $__custosAnagramQueriesResult = array();
    foreach ($queries as $__custosAnagramQueriesQuery) {
        $__custosAnagramQueriesStartA = $__custosAnagramQueriesQuery[0];
        $__custosAnagramQueriesStartB = $__custosAnagramQueriesQuery[1];
        $__custosAnagramQueriesLengthA = $__custosAnagramQueriesQuery[2];
        $__custosAnagramQueriesLengthB = $__custosAnagramQueriesLengthA;
        if ($__custosAnagramQueriesStartA >= $__custosAnagramQueriesCount) {
            $__custosAnagramQueriesLengthA = 0;
        } elseif ($__custosAnagramQueriesLengthA > $__custosAnagramQueriesCount - $__custosAnagramQueriesStartA) {
            $__custosAnagramQueriesLengthA = $__custosAnagramQueriesCount - $__custosAnagramQueriesStartA;
        }
        if ($__custosAnagramQueriesStartB >= $__custosAnagramQueriesCount) {
            $__custosAnagramQueriesLengthB = 0;
        } elseif ($__custosAnagramQueriesLengthB > $__custosAnagramQueriesCount - $__custosAnagramQueriesStartB) {
            $__custosAnagramQueriesLengthB = $__custosAnagramQueriesCount - $__custosAnagramQueriesStartB;
        }
        if ($__custosAnagramQueriesLengthA !== $__custosAnagramQueriesLengthB) {
            $__custosAnagramQueriesResult[] = false;
            continue;
        }
        if ($__custosAnagramQueriesLengthA === 0) {
            $__custosAnagramQueriesResult[] = true;
            continue;
        }
        $__custosAnagramQueriesEndA = $__custosAnagramQueriesStartA + $__custosAnagramQueriesLengthA;
        $__custosAnagramQueriesEndB = $__custosAnagramQueriesStartB + $__custosAnagramQueriesLengthB;
        $__custosAnagramQueriesEqual = true;
        foreach ($__custosAnagramQueriesBuckets as $__custosAnagramQueriesItems) {
            if ($__custosAnagramQueriesLower(
                $__custosAnagramQueriesItems,
                $__custosAnagramQueriesEndA
            ) - $__custosAnagramQueriesLower(
                $__custosAnagramQueriesItems,
                $__custosAnagramQueriesStartA
            ) !== $__custosAnagramQueriesLower(
                $__custosAnagramQueriesItems,
                $__custosAnagramQueriesEndB
            ) - $__custosAnagramQueriesLower(
                $__custosAnagramQueriesItems,
                $__custosAnagramQueriesStartB
            )) {
                $__custosAnagramQueriesEqual = false;
                break;
            }
        }
        $__custosAnagramQueriesResult[] = $__custosAnagramQueriesEqual;
    }

    return $__custosAnagramQueriesResult;
}
```

## Divergences

Native rule; no upstream counterpart.
