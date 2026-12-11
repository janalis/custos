---
id: RepeatedRangePredecessorScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangePredecessorScan

## Summary

Index repeated range-predecessor queries instead of scanning each slice. Repeated work can become O((n + q) log(n + q)) time with O(n + q) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a best value to null and traverse global array_slice(values, query[0], query[1]). If a value is at most query[2] and the best is identical to null (in either operand order) or the value is strictly greater than the best, assign that value to the best. Append the best after traversal and return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters and captures, defaults, variadics, superglobals and captured algorithm-role locals.

The slice may be assigned to a distinct local adjacent to the best initializer, in either order, followed by the traversal and append. Exclude other uses, aliases and captures of the slice local.

## Exceptions (no report)

Exclude altered comparisons, bounds, operands, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range predecessors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Fully validate values as nonreferenced native integers, including negative values. Require each query to be a nonreferenced exact array with keys 0, 1 and 2 containing nonreferenced native integers, with nonnegative offset and length and a signed threshold.

Sort values and queries by ascending value or threshold, respectively, with integer comparisons. Activate every value less than or equal to the current threshold in a nullable maximum segment tree indexed by original position. Query the clipped positional interval and retain null for empty ranges or absent qualifying values. Restore original query order. Check tree doubling, counters and index arithmetic before indexed processing; clamp length before adding offsets. Preserve sequential output keys and input pointer state.

Unsupported values, references, bounds or sizes run the original body after temporary cleanup, preserving native coercions, warnings, errors and side effects. Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function predecessors(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range predecessors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space.">foreach ($queries as $query) {
        $best = null;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value <= $query[2] && (null === $best || $value > $best)) {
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

function predecessors(array $values, array $queries)
{
    $__custosRangePredecessorCount = \count($values);
    if (
        $__custosRangePredecessorCount < 2
        || $__custosRangePredecessorCount > \intdiv(\PHP_INT_MAX, 2)
        || \count($queries) < $__custosRangePredecessorCount
    ) {
        unset(
            $__custosRangePredecessorCount,
            $__custosRangePredecessorKey,
            $__custosRangePredecessorValue,
            $__custosRangePredecessorQuery,
            $__custosRangePredecessorValues,
            $__custosRangePredecessorQueries,
            $__custosRangePredecessorPosition,
            $__custosRangePredecessorOffset,
            $__custosRangePredecessorLength,
            $__custosRangePredecessorOrder,
            $__custosRangePredecessorCompare,
            $__custosRangePredecessorA,
            $__custosRangePredecessorB,
            $__custosRangePredecessorTree,
            $__custosRangePredecessorNode,
            $__custosRangePredecessorChild,
            $__custosRangePredecessorFirst,
            $__custosRangePredecessorSecond,
            $__custosRangePredecessorAt,
            $__custosRangePredecessorLeft,
            $__custosRangePredecessorRight,
            $__custosRangePredecessorBest,
            $__custosRangePredecessorCandidate,
            $__custosRangePredecessorResult
        );
        $out = [];
        foreach ($queries as $query) {
            $best = null;
            foreach (array_slice($values, $query[0], $query[1]) as $value) {
                if ($value <= $query[2] && (null === $best || $value > $best)) {
                    $best = $value;
                }
            }
            $out[] = $best;
        }

        return $out;
    }
    foreach ($values as $__custosRangePredecessorKey => $__custosRangePredecessorValue) {
        if (
            !\is_int($__custosRangePredecessorValue)
            || \ReflectionReference::fromArrayElement($values, $__custosRangePredecessorKey) !== null
        ) {
            unset(
                $__custosRangePredecessorCount,
                $__custosRangePredecessorKey,
                $__custosRangePredecessorValue,
                $__custosRangePredecessorQuery,
                $__custosRangePredecessorValues,
                $__custosRangePredecessorQueries,
                $__custosRangePredecessorPosition,
                $__custosRangePredecessorOffset,
                $__custosRangePredecessorLength,
                $__custosRangePredecessorOrder,
                $__custosRangePredecessorCompare,
                $__custosRangePredecessorA,
                $__custosRangePredecessorB,
                $__custosRangePredecessorTree,
                $__custosRangePredecessorNode,
                $__custosRangePredecessorChild,
                $__custosRangePredecessorFirst,
                $__custosRangePredecessorSecond,
                $__custosRangePredecessorAt,
                $__custosRangePredecessorLeft,
                $__custosRangePredecessorRight,
                $__custosRangePredecessorBest,
                $__custosRangePredecessorCandidate,
                $__custosRangePredecessorResult
            );
            $out = [];
            foreach ($queries as $query) {
                $best = null;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value <= $query[2] && (null === $best || $value > $best)) {
                        $best = $value;
                    }
                }
                $out[] = $best;
            }

            return $out;
        }
    }
    foreach ($queries as $__custosRangePredecessorKey => $__custosRangePredecessorQuery) {
        if (
            !\is_array($__custosRangePredecessorQuery)
            || \count($__custosRangePredecessorQuery) !== 3
            || !\array_key_exists(0, $__custosRangePredecessorQuery)
            || !\array_key_exists(1, $__custosRangePredecessorQuery)
            || !\array_key_exists(2, $__custosRangePredecessorQuery)
            || !\is_int($__custosRangePredecessorQuery[0])
            || !\is_int($__custosRangePredecessorQuery[1])
            || !\is_int($__custosRangePredecessorQuery[2])
            || $__custosRangePredecessorQuery[0] < 0
            || $__custosRangePredecessorQuery[1] < 0
            || \ReflectionReference::fromArrayElement($queries, $__custosRangePredecessorKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangePredecessorQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangePredecessorQuery, 1) !== null
            || \ReflectionReference::fromArrayElement($__custosRangePredecessorQuery, 2) !== null
        ) {
            unset(
                $__custosRangePredecessorCount,
                $__custosRangePredecessorKey,
                $__custosRangePredecessorValue,
                $__custosRangePredecessorQuery,
                $__custosRangePredecessorValues,
                $__custosRangePredecessorQueries,
                $__custosRangePredecessorPosition,
                $__custosRangePredecessorOffset,
                $__custosRangePredecessorLength,
                $__custosRangePredecessorOrder,
                $__custosRangePredecessorCompare,
                $__custosRangePredecessorA,
                $__custosRangePredecessorB,
                $__custosRangePredecessorTree,
                $__custosRangePredecessorNode,
                $__custosRangePredecessorChild,
                $__custosRangePredecessorFirst,
                $__custosRangePredecessorSecond,
                $__custosRangePredecessorAt,
                $__custosRangePredecessorLeft,
                $__custosRangePredecessorRight,
                $__custosRangePredecessorBest,
                $__custosRangePredecessorCandidate,
                $__custosRangePredecessorResult
            );
            $out = [];
            foreach ($queries as $query) {
                $best = null;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value <= $query[2] && (null === $best || $value > $best)) {
                        $best = $value;
                    }
                }
                $out[] = $best;
            }

            return $out;
        }
    }
    $__custosRangePredecessorValues = array();
    $__custosRangePredecessorPosition = 0;
    foreach ($values as $__custosRangePredecessorValue) {
        $__custosRangePredecessorValues[] = array($__custosRangePredecessorValue, $__custosRangePredecessorPosition);
        $__custosRangePredecessorPosition++;
    }
    $__custosRangePredecessorQueries = array();
    $__custosRangePredecessorOrder = 0;
    foreach ($queries as $__custosRangePredecessorQuery) {
        $__custosRangePredecessorOffset = $__custosRangePredecessorQuery[0];
        $__custosRangePredecessorLength = $__custosRangePredecessorQuery[1];
        if ($__custosRangePredecessorOffset >= $__custosRangePredecessorCount) {
            $__custosRangePredecessorLength = 0;
        } elseif ($__custosRangePredecessorLength > $__custosRangePredecessorCount - $__custosRangePredecessorOffset) {
            $__custosRangePredecessorLength = $__custosRangePredecessorCount - $__custosRangePredecessorOffset;
        }
        $__custosRangePredecessorQueries[] = array(
            $__custosRangePredecessorQuery[2],
            $__custosRangePredecessorOffset,
            $__custosRangePredecessorLength,
            $__custosRangePredecessorOrder
        );
        $__custosRangePredecessorOrder++;
    }
    $__custosRangePredecessorCompare = static function (
        array $__custosRangePredecessorA,
        array $__custosRangePredecessorB
    ) { return $__custosRangePredecessorA[0] <=> $__custosRangePredecessorB[0]; };
    \usort($__custosRangePredecessorValues, $__custosRangePredecessorCompare);
    \usort($__custosRangePredecessorQueries, $__custosRangePredecessorCompare);
    $__custosRangePredecessorTree = \array_fill(0, $__custosRangePredecessorCount * 2, null);
    $__custosRangePredecessorResult = \array_fill(0, $__custosRangePredecessorOrder, null);
    $__custosRangePredecessorAt = 0;
    foreach ($__custosRangePredecessorQueries as $__custosRangePredecessorQuery) {
        while (
            $__custosRangePredecessorAt < $__custosRangePredecessorCount
            && $__custosRangePredecessorValues[$__custosRangePredecessorAt][0] <= $__custosRangePredecessorQuery[0]
        ) {
            $__custosRangePredecessorNode = $__custosRangePredecessorCount + $__custosRangePredecessorValues[$__custosRangePredecessorAt][1];
            $__custosRangePredecessorTree[$__custosRangePredecessorNode] = $__custosRangePredecessorValues[$__custosRangePredecessorAt][0];
            $__custosRangePredecessorAt++;
            while ($__custosRangePredecessorNode > 1) {
                $__custosRangePredecessorNode = \intdiv($__custosRangePredecessorNode, 2);
                $__custosRangePredecessorChild = $__custosRangePredecessorNode * 2;
                $__custosRangePredecessorFirst = $__custosRangePredecessorTree[$__custosRangePredecessorChild];
                $__custosRangePredecessorSecond = $__custosRangePredecessorTree[$__custosRangePredecessorChild + 1];
                $__custosRangePredecessorTree[$__custosRangePredecessorNode] = $__custosRangePredecessorFirst === null ? $__custosRangePredecessorSecond : ($__custosRangePredecessorSecond === null || $__custosRangePredecessorFirst > $__custosRangePredecessorSecond ? $__custosRangePredecessorFirst : $__custosRangePredecessorSecond);
            }
        }
        if ($__custosRangePredecessorQuery[2] === 0) {
            continue;
        }
        $__custosRangePredecessorLeft = $__custosRangePredecessorCount + $__custosRangePredecessorQuery[1];
        $__custosRangePredecessorRight = $__custosRangePredecessorLeft + $__custosRangePredecessorQuery[2];
        $__custosRangePredecessorBest = null;
        while ($__custosRangePredecessorLeft < $__custosRangePredecessorRight) {
            if ($__custosRangePredecessorLeft % 2 !== 0) {
                $__custosRangePredecessorCandidate = $__custosRangePredecessorTree[$__custosRangePredecessorLeft];
                if (
                    $__custosRangePredecessorCandidate !== null
                    && ($__custosRangePredecessorBest === null || $__custosRangePredecessorCandidate > $__custosRangePredecessorBest)
                ) {
                    $__custosRangePredecessorBest = $__custosRangePredecessorCandidate;
                }
                $__custosRangePredecessorLeft++;
            }
            if ($__custosRangePredecessorRight % 2 !== 0) {
                $__custosRangePredecessorRight--;
                $__custosRangePredecessorCandidate = $__custosRangePredecessorTree[$__custosRangePredecessorRight];
                if (
                    $__custosRangePredecessorCandidate !== null
                    && ($__custosRangePredecessorBest === null || $__custosRangePredecessorCandidate > $__custosRangePredecessorBest)
                ) {
                    $__custosRangePredecessorBest = $__custosRangePredecessorCandidate;
                }
            }
            $__custosRangePredecessorLeft = \intdiv($__custosRangePredecessorLeft, 2);
            $__custosRangePredecessorRight = \intdiv($__custosRangePredecessorRight, 2);
        }
        $__custosRangePredecessorResult[$__custosRangePredecessorQuery[3]] = $__custosRangePredecessorBest;
    }

    return $__custosRangePredecessorResult;
}
```

## Divergences

Native rule; no upstream counterpart.
