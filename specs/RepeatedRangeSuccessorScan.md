---
id: RepeatedRangeSuccessorScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeSuccessorScan

## Summary

Index repeated range-successor queries instead of scanning each slice. Repeated work can become O((n + q) log(n + q)) time with O(n + q) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a best value to null and traverse global array_slice(values, query[0], query[1]). If a value is at least query[2] and the best is identical to null (in either operand order) or the value is strictly smaller than the best, assign that value to the best. Append the best after traversal and return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals.

The slice may be assigned to a distinct local adjacent to the best initializer, in either order, followed by the traversal and append. Exclude other uses, aliases and captures of the slice local.

## Exceptions (no report)

Exclude altered comparisons, bounds, operands, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range successors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Fully validate values as nonreferenced native integers, including negative values. Require each query to be a nonreferenced exact array with keys 0, 1 and 2 containing nonreferenced native integers, with nonnegative offset and length and a signed threshold.

Sort values and queries by descending value or threshold, respectively, with integer comparisons. Activate every value greater than or equal to the current threshold in a nullable minimum segment tree indexed by original position. Query the clipped positional interval and retain null for empty ranges or absent qualifying values. Restore original query order. Check tree doubling, counters and index arithmetic before indexed processing; clamp length before adding offsets. Preserve sequential output keys and input pointer state.

Unsupported values, references, bounds or sizes run the original body after temporary cleanup, preserving native coercions, warnings, errors and side effects. Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function successors(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range successors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.">foreach ($queries as $query) {
        $best = null;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value >= $query[2] && (null === $best || $value < $best)) {
                $best = $value;
            }
        }
        $out[] = $best;
    }</warning>

    return $out;
}
```

```php
<?php

function successors(array $values, array $queries)
{
    $__custosRangeSuccessorCount = \count($values);
    if (
        $__custosRangeSuccessorCount < 2
        || $__custosRangeSuccessorCount > \intdiv(\PHP_INT_MAX, 2)
        || \count($queries) < $__custosRangeSuccessorCount
    ) {
        unset(
            $__custosRangeSuccessorCount,
            $__custosRangeSuccessorKey,
            $__custosRangeSuccessorValue,
            $__custosRangeSuccessorQuery,
            $__custosRangeSuccessorValues,
            $__custosRangeSuccessorQueries,
            $__custosRangeSuccessorPosition,
            $__custosRangeSuccessorOffset,
            $__custosRangeSuccessorLength,
            $__custosRangeSuccessorOrder,
            $__custosRangeSuccessorCompare,
            $__custosRangeSuccessorA,
            $__custosRangeSuccessorB,
            $__custosRangeSuccessorTree,
            $__custosRangeSuccessorNode,
            $__custosRangeSuccessorChild,
            $__custosRangeSuccessorFirst,
            $__custosRangeSuccessorSecond,
            $__custosRangeSuccessorAt,
            $__custosRangeSuccessorLeft,
            $__custosRangeSuccessorRight,
            $__custosRangeSuccessorBest,
            $__custosRangeSuccessorCandidate,
            $__custosRangeSuccessorResult
        );
        $out = [];
        foreach ($queries as $query) {
            $best = null;
            foreach (array_slice($values, $query[0], $query[1]) as $value) {
                if ($value >= $query[2] && (null === $best || $value < $best)) {
                    $best = $value;
                }
            }
            $out[] = $best;
        }

        return $out;
    }
    foreach ($values as $__custosRangeSuccessorKey => $__custosRangeSuccessorValue) {
        if (
            !\is_int($__custosRangeSuccessorValue)
            || \ReflectionReference::fromArrayElement($values, $__custosRangeSuccessorKey) !== null
        ) {
            unset(
                $__custosRangeSuccessorCount,
                $__custosRangeSuccessorKey,
                $__custosRangeSuccessorValue,
                $__custosRangeSuccessorQuery,
                $__custosRangeSuccessorValues,
                $__custosRangeSuccessorQueries,
                $__custosRangeSuccessorPosition,
                $__custosRangeSuccessorOffset,
                $__custosRangeSuccessorLength,
                $__custosRangeSuccessorOrder,
                $__custosRangeSuccessorCompare,
                $__custosRangeSuccessorA,
                $__custosRangeSuccessorB,
                $__custosRangeSuccessorTree,
                $__custosRangeSuccessorNode,
                $__custosRangeSuccessorChild,
                $__custosRangeSuccessorFirst,
                $__custosRangeSuccessorSecond,
                $__custosRangeSuccessorAt,
                $__custosRangeSuccessorLeft,
                $__custosRangeSuccessorRight,
                $__custosRangeSuccessorBest,
                $__custosRangeSuccessorCandidate,
                $__custosRangeSuccessorResult
            );
            $out = [];
            foreach ($queries as $query) {
                $best = null;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value >= $query[2] && (null === $best || $value < $best)) {
                        $best = $value;
                    }
                }
                $out[] = $best;
            }

            return $out;
        }
    }
    foreach ($queries as $__custosRangeSuccessorKey => $__custosRangeSuccessorQuery) {
        if (
            !\is_array($__custosRangeSuccessorQuery)
            || \count($__custosRangeSuccessorQuery) !== 3
            || !\array_key_exists(0, $__custosRangeSuccessorQuery)
            || !\array_key_exists(1, $__custosRangeSuccessorQuery)
            || !\array_key_exists(2, $__custosRangeSuccessorQuery)
            || !\is_int($__custosRangeSuccessorQuery[0])
            || !\is_int($__custosRangeSuccessorQuery[1])
            || !\is_int($__custosRangeSuccessorQuery[2])
            || $__custosRangeSuccessorQuery[0] < 0
            || $__custosRangeSuccessorQuery[1] < 0
            || \ReflectionReference::fromArrayElement($queries, $__custosRangeSuccessorKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeSuccessorQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeSuccessorQuery, 1) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeSuccessorQuery, 2) !== null
        ) {
            unset(
                $__custosRangeSuccessorCount,
                $__custosRangeSuccessorKey,
                $__custosRangeSuccessorValue,
                $__custosRangeSuccessorQuery,
                $__custosRangeSuccessorValues,
                $__custosRangeSuccessorQueries,
                $__custosRangeSuccessorPosition,
                $__custosRangeSuccessorOffset,
                $__custosRangeSuccessorLength,
                $__custosRangeSuccessorOrder,
                $__custosRangeSuccessorCompare,
                $__custosRangeSuccessorA,
                $__custosRangeSuccessorB,
                $__custosRangeSuccessorTree,
                $__custosRangeSuccessorNode,
                $__custosRangeSuccessorChild,
                $__custosRangeSuccessorFirst,
                $__custosRangeSuccessorSecond,
                $__custosRangeSuccessorAt,
                $__custosRangeSuccessorLeft,
                $__custosRangeSuccessorRight,
                $__custosRangeSuccessorBest,
                $__custosRangeSuccessorCandidate,
                $__custosRangeSuccessorResult
            );
            $out = [];
            foreach ($queries as $query) {
                $best = null;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value >= $query[2] && (null === $best || $value < $best)) {
                        $best = $value;
                    }
                }
                $out[] = $best;
            }

            return $out;
        }
    }
    $__custosRangeSuccessorValues = array();
    $__custosRangeSuccessorPosition = 0;
    foreach ($values as $__custosRangeSuccessorValue) {
        $__custosRangeSuccessorValues[] = array($__custosRangeSuccessorValue, $__custosRangeSuccessorPosition);
        $__custosRangeSuccessorPosition++;
    }
    $__custosRangeSuccessorQueries = array();
    $__custosRangeSuccessorOrder = 0;
    foreach ($queries as $__custosRangeSuccessorQuery) {
        $__custosRangeSuccessorOffset = $__custosRangeSuccessorQuery[0];
        $__custosRangeSuccessorLength = $__custosRangeSuccessorQuery[1];
        if ($__custosRangeSuccessorOffset >= $__custosRangeSuccessorCount) {
            $__custosRangeSuccessorLength = 0;
        } elseif ($__custosRangeSuccessorLength > $__custosRangeSuccessorCount - $__custosRangeSuccessorOffset) {
            $__custosRangeSuccessorLength = $__custosRangeSuccessorCount - $__custosRangeSuccessorOffset;
        }
        $__custosRangeSuccessorQueries[] = array(
            $__custosRangeSuccessorQuery[2],
            $__custosRangeSuccessorOffset,
            $__custosRangeSuccessorLength,
            $__custosRangeSuccessorOrder
        );
        $__custosRangeSuccessorOrder++;
    }
    $__custosRangeSuccessorCompare = static function (
        array $__custosRangeSuccessorA,
        array $__custosRangeSuccessorB
    ) { return $__custosRangeSuccessorB[0] <=> $__custosRangeSuccessorA[0]; };
    \usort($__custosRangeSuccessorValues, $__custosRangeSuccessorCompare);
    \usort($__custosRangeSuccessorQueries, $__custosRangeSuccessorCompare);
    $__custosRangeSuccessorTree = \array_fill(0, $__custosRangeSuccessorCount * 2, null);
    $__custosRangeSuccessorResult = \array_fill(0, $__custosRangeSuccessorOrder, null);
    $__custosRangeSuccessorAt = 0;
    foreach ($__custosRangeSuccessorQueries as $__custosRangeSuccessorQuery) {
        while (
            $__custosRangeSuccessorAt < $__custosRangeSuccessorCount
            && $__custosRangeSuccessorValues[$__custosRangeSuccessorAt][0] >= $__custosRangeSuccessorQuery[0]
        ) {
            $__custosRangeSuccessorNode = $__custosRangeSuccessorCount + $__custosRangeSuccessorValues[$__custosRangeSuccessorAt][1];
            $__custosRangeSuccessorTree[$__custosRangeSuccessorNode] = $__custosRangeSuccessorValues[$__custosRangeSuccessorAt][0];
            $__custosRangeSuccessorAt++;
            while ($__custosRangeSuccessorNode > 1) {
                $__custosRangeSuccessorNode = \intdiv($__custosRangeSuccessorNode, 2);
                $__custosRangeSuccessorChild = $__custosRangeSuccessorNode * 2;
                $__custosRangeSuccessorFirst = $__custosRangeSuccessorTree[$__custosRangeSuccessorChild];
                $__custosRangeSuccessorSecond = $__custosRangeSuccessorTree[$__custosRangeSuccessorChild + 1];
                $__custosRangeSuccessorTree[$__custosRangeSuccessorNode] = $__custosRangeSuccessorFirst === null ? $__custosRangeSuccessorSecond : ($__custosRangeSuccessorSecond === null || $__custosRangeSuccessorFirst < $__custosRangeSuccessorSecond ? $__custosRangeSuccessorFirst : $__custosRangeSuccessorSecond);
            }
        }
        if ($__custosRangeSuccessorQuery[2] === 0) {
            continue;
        }
        $__custosRangeSuccessorLeft = $__custosRangeSuccessorCount + $__custosRangeSuccessorQuery[1];
        $__custosRangeSuccessorRight = $__custosRangeSuccessorLeft + $__custosRangeSuccessorQuery[2];
        $__custosRangeSuccessorBest = null;
        while ($__custosRangeSuccessorLeft < $__custosRangeSuccessorRight) {
            if ($__custosRangeSuccessorLeft % 2 !== 0) {
                $__custosRangeSuccessorCandidate = $__custosRangeSuccessorTree[$__custosRangeSuccessorLeft];
                if (
                    $__custosRangeSuccessorCandidate !== null
                    && ($__custosRangeSuccessorBest === null || $__custosRangeSuccessorCandidate < $__custosRangeSuccessorBest)
                ) {
                    $__custosRangeSuccessorBest = $__custosRangeSuccessorCandidate;
                }
                $__custosRangeSuccessorLeft++;
            }
            if ($__custosRangeSuccessorRight % 2 !== 0) {
                $__custosRangeSuccessorRight--;
                $__custosRangeSuccessorCandidate = $__custosRangeSuccessorTree[$__custosRangeSuccessorRight];
                if (
                    $__custosRangeSuccessorCandidate !== null
                    && ($__custosRangeSuccessorBest === null || $__custosRangeSuccessorCandidate < $__custosRangeSuccessorBest)
                ) {
                    $__custosRangeSuccessorBest = $__custosRangeSuccessorCandidate;
                }
            }
            $__custosRangeSuccessorLeft = \intdiv($__custosRangeSuccessorLeft, 2);
            $__custosRangeSuccessorRight = \intdiv($__custosRangeSuccessorRight, 2);
        }
        $__custosRangeSuccessorResult[$__custosRangeSuccessorQuery[3]] = $__custosRangeSuccessorBest;
    }

    return $__custosRangeSuccessorResult;
}
```

## Divergences

Native rule; no upstream counterpart.
