---
id: RepeatedRangeBoundedCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeBoundedCount

## Summary

Index repeated bounded counts within array slices. Repeated work can become O((n + q) log(n + q)) time with O(n + q) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a counter to zero and traverse global `array_slice(values, query[0], query[1])`. Increment the counter only when the value is at least `query[2]` and at most `query[3]`, in that order. Append the counter after traversal and return the output list. Require positional arguments, distinct ordinary locals, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals.

## Exceptions

Exclude changed operands, comparisons, initializers, additional statements, keyed loops and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index bounded range counts: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.`

The bounds describe repeated work, without promising a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Validate values as nonreferenced native integers. Each query must be a nonreferenced exact array with keys 0, 1, 2 and 3 containing nonreferenced native integers. Offset and length must be nonnegative. Bounds may be signed integers.

Sort values by value and process two threshold events per query: subtract the count strictly below the lower bound and add the count at most the upper bound. Maintain positional counts in a Fenwick index, and restore original query order. Empty clipped slices and reversed bounds return zero. Clamp length before adding offsets; never adjust either threshold by one. Check doubled query storage and index increment arithmetic before indexed processing. Preserve sequential output keys and input pointer state.

Unsupported values, references, bounds or sizes execute the full original body after temporary cleanup, retaining native coercions, warnings, errors and side effects. Exclude fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function bounded(array $values, array $queries)
{
    $out = [];
    <warning descr="Index bounded range counts: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value >= $query[2] && $value <= $query[3]) {
                ++$count;
            }
        }
        $out[] = $count;
    }</warning>

    return $out;
}
```

```php
<?php

function bounded(array $values, array $queries)
{
    $__custosBoundedCountCount = \count($values);
    $__custosBoundedCountQueryCount = \count($queries);
    if (
        $__custosBoundedCountCount < 2
        || $__custosBoundedCountQueryCount < $__custosBoundedCountCount
        || $__custosBoundedCountCount === \PHP_INT_MAX
        || $__custosBoundedCountQueryCount > \intdiv(\PHP_INT_MAX, 2)
    ) {
        unset(
            $__custosBoundedCountCount,
            $__custosBoundedCountQueryCount,
            $__custosBoundedCountRows,
            $__custosBoundedCountPosition,
            $__custosBoundedCountKey,
            $__custosBoundedCountValue,
            $__custosBoundedCountQueries,
            $__custosBoundedCountOrdinal,
            $__custosBoundedCountQuery,
            $__custosBoundedCountStart,
            $__custosBoundedCountLength,
            $__custosBoundedCountCompare,
            $__custosBoundedCountA,
            $__custosBoundedCountB,
            $__custosBoundedCountTree,
            $__custosBoundedCountResult,
            $__custosBoundedCountPrefix,
            $__custosBoundedCountItems,
            $__custosBoundedCountIndex,
            $__custosBoundedCountSum,
            $__custosBoundedCountAt,
            $__custosBoundedCountStep
        );
        $out = [];
        foreach ($queries as $query) {
            $count = 0;
            foreach (array_slice($values, $query[0], $query[1]) as $value) {
                if ($value >= $query[2] && $value <= $query[3]) {
                    ++$count;
                }
            }
            $out[] = $count;
        }

        return $out;
    }
    $__custosBoundedCountRows = array();
    $__custosBoundedCountPosition = 0;
    foreach ($values as $__custosBoundedCountKey => $__custosBoundedCountValue) {
        if (
            !\is_int($__custosBoundedCountValue)
            || \ReflectionReference::fromArrayElement($values, $__custosBoundedCountKey) !== null
        ) {
            unset(
                $__custosBoundedCountCount,
                $__custosBoundedCountQueryCount,
                $__custosBoundedCountRows,
                $__custosBoundedCountPosition,
                $__custosBoundedCountKey,
                $__custosBoundedCountValue,
                $__custosBoundedCountQueries,
                $__custosBoundedCountOrdinal,
                $__custosBoundedCountQuery,
                $__custosBoundedCountStart,
                $__custosBoundedCountLength,
                $__custosBoundedCountCompare,
                $__custosBoundedCountA,
                $__custosBoundedCountB,
                $__custosBoundedCountTree,
                $__custosBoundedCountResult,
                $__custosBoundedCountPrefix,
                $__custosBoundedCountItems,
                $__custosBoundedCountIndex,
                $__custosBoundedCountSum,
                $__custosBoundedCountAt,
                $__custosBoundedCountStep
            );
            $out = [];
            foreach ($queries as $query) {
                $count = 0;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value >= $query[2] && $value <= $query[3]) {
                        ++$count;
                    }
                }
                $out[] = $count;
            }

            return $out;
        }
        $__custosBoundedCountRows[] = array($__custosBoundedCountValue, $__custosBoundedCountPosition);
        $__custosBoundedCountPosition++;
    }
    $__custosBoundedCountQueries = array();
    $__custosBoundedCountOrdinal = 0;
    foreach ($queries as $__custosBoundedCountKey => $__custosBoundedCountQuery) {
        if (
            !\is_array($__custosBoundedCountQuery)
            || \count($__custosBoundedCountQuery) !== 4
            || !\array_key_exists(0, $__custosBoundedCountQuery)
            || !\array_key_exists(1, $__custosBoundedCountQuery)
            || !\array_key_exists(2, $__custosBoundedCountQuery)
            || !\array_key_exists(3, $__custosBoundedCountQuery)
            || !\is_int($__custosBoundedCountQuery[0])
            || !\is_int($__custosBoundedCountQuery[1])
            || !\is_int($__custosBoundedCountQuery[2])
            || !\is_int($__custosBoundedCountQuery[3])
            || $__custosBoundedCountQuery[0] < 0
            || $__custosBoundedCountQuery[1] < 0
            || \ReflectionReference::fromArrayElement($queries, $__custosBoundedCountKey) !== null
            || \ReflectionReference::fromArrayElement($__custosBoundedCountQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosBoundedCountQuery, 1) !== null
            || \ReflectionReference::fromArrayElement($__custosBoundedCountQuery, 2) !== null
            || \ReflectionReference::fromArrayElement($__custosBoundedCountQuery, 3) !== null
        ) {
            unset(
                $__custosBoundedCountCount,
                $__custosBoundedCountQueryCount,
                $__custosBoundedCountRows,
                $__custosBoundedCountPosition,
                $__custosBoundedCountKey,
                $__custosBoundedCountValue,
                $__custosBoundedCountQueries,
                $__custosBoundedCountOrdinal,
                $__custosBoundedCountQuery,
                $__custosBoundedCountStart,
                $__custosBoundedCountLength,
                $__custosBoundedCountCompare,
                $__custosBoundedCountA,
                $__custosBoundedCountB,
                $__custosBoundedCountTree,
                $__custosBoundedCountResult,
                $__custosBoundedCountPrefix,
                $__custosBoundedCountItems,
                $__custosBoundedCountIndex,
                $__custosBoundedCountSum,
                $__custosBoundedCountAt,
                $__custosBoundedCountStep
            );
            $out = [];
            foreach ($queries as $query) {
                $count = 0;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value >= $query[2] && $value <= $query[3]) {
                        ++$count;
                    }
                }
                $out[] = $count;
            }

            return $out;
        }
        $__custosBoundedCountStart = $__custosBoundedCountQuery[0];
        if ($__custosBoundedCountStart > $__custosBoundedCountCount) {
            $__custosBoundedCountStart = $__custosBoundedCountCount;
        }
        $__custosBoundedCountLength = $__custosBoundedCountQuery[1];
        if ($__custosBoundedCountLength > $__custosBoundedCountCount - $__custosBoundedCountStart) {
            $__custosBoundedCountLength = $__custosBoundedCountCount - $__custosBoundedCountStart;
        }
        if ($__custosBoundedCountLength > 0 && $__custosBoundedCountQuery[2] <= $__custosBoundedCountQuery[3]) {
            $__custosBoundedCountQueries[] = array(
                $__custosBoundedCountQuery[2],
                0,
                $__custosBoundedCountStart,
                $__custosBoundedCountStart + $__custosBoundedCountLength,
                $__custosBoundedCountOrdinal,
                -1
            );
            $__custosBoundedCountQueries[] = array(
                $__custosBoundedCountQuery[3],
                1,
                $__custosBoundedCountStart,
                $__custosBoundedCountStart + $__custosBoundedCountLength,
                $__custosBoundedCountOrdinal,
                1
            );
        }
        $__custosBoundedCountOrdinal++;
    }
    $__custosBoundedCountCompare = static function (
        array $__custosBoundedCountA,
        array $__custosBoundedCountB
    ) { return $__custosBoundedCountA[0] <=> $__custosBoundedCountB[0]; };
    \usort($__custosBoundedCountRows, $__custosBoundedCountCompare);
    $__custosBoundedCountCompare = static function (
        array $__custosBoundedCountA,
        array $__custosBoundedCountB
    ) { return ($__custosBoundedCountA[0] <=> $__custosBoundedCountB[0]) ?: ($__custosBoundedCountA[1] <=> $__custosBoundedCountB[1]); };
    \usort($__custosBoundedCountQueries, $__custosBoundedCountCompare);
    $__custosBoundedCountTree = \array_fill(0, $__custosBoundedCountCount + 1, 0);
    $__custosBoundedCountResult = \array_fill(0, $__custosBoundedCountQueryCount, 0);
    $__custosBoundedCountPrefix = static function (array $__custosBoundedCountItems, int $__custosBoundedCountIndex) {
        $__custosBoundedCountSum = 0;
        while ($__custosBoundedCountIndex > 0) {
            $__custosBoundedCountSum += $__custosBoundedCountItems[$__custosBoundedCountIndex];
            $__custosBoundedCountIndex -= $__custosBoundedCountIndex & (-$__custosBoundedCountIndex);
        }

        return $__custosBoundedCountSum;
    };
    $__custosBoundedCountAt = 0;
    foreach ($__custosBoundedCountQueries as $__custosBoundedCountQuery) {
        while (
            $__custosBoundedCountAt < $__custosBoundedCountCount
            && ($__custosBoundedCountRows[$__custosBoundedCountAt][0] < $__custosBoundedCountQuery[0] || ($__custosBoundedCountQuery[1] === 1 && $__custosBoundedCountRows[$__custosBoundedCountAt][0] === $__custosBoundedCountQuery[0]))
        ) {
            $__custosBoundedCountIndex = $__custosBoundedCountRows[$__custosBoundedCountAt][1] + 1;
            while ($__custosBoundedCountIndex <= $__custosBoundedCountCount) {
                $__custosBoundedCountTree[$__custosBoundedCountIndex]++;
                $__custosBoundedCountStep = $__custosBoundedCountIndex & (-$__custosBoundedCountIndex);
                if ($__custosBoundedCountStep > $__custosBoundedCountCount - $__custosBoundedCountIndex) {
                    break;
                }
                $__custosBoundedCountIndex += $__custosBoundedCountStep;
            }
            $__custosBoundedCountAt++;
        }
        $__custosBoundedCountResult[$__custosBoundedCountQuery[4]] += $__custosBoundedCountQuery[5] * ($__custosBoundedCountPrefix(
            $__custosBoundedCountTree,
            $__custosBoundedCountQuery[3]
        ) - $__custosBoundedCountPrefix($__custosBoundedCountTree, $__custosBoundedCountQuery[2]));
    }

    return $__custosBoundedCountResult;
}
```

## Divergences

Native rule; no upstream counterpart.
