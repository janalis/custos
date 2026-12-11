---
id: RepeatedRangeKthSelection
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeKthSelection

## Summary

Index repeated slice order statistics with persistent prefix frequencies instead of sorting every slice. O(q*w log w) repeated sorting can become O(n log n+q log n) time with O(n log n) auxiliary space, excluding output.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty result list, iterates over queries, assigns array_slice(values, query[0], query[1]) to a distinct local slice, globally sorts it ascending or descending with default flags, appends slice[query[2]], and returns the result. Require exact bodies, positional resolved builtin calls, distinct ordinary locals, by-value loops without key binding, and square-bracket indexes. Exclude reference callables, reference/default/variadic parameters, reference captures, captured algorithm-role locals, superglobals and extra work.

## Exceptions (no report)

Exclude arithmetic means, different rank expressions, reversed argument roles, custom sorting, named or unpacked arguments, keyed outputs and altered algorithms.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index repeated range ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.`

n is input cardinality, q is query count and w is slice cardinality. Ranks are zero-based positions after the selected sort direction. This bound concerns repeated work and does not promise every workload is faster.

## Fix

On PHP 8.0 or later offer a risky guarded whole-callable rewrite for nonreferenced integer input cells and exact nonreferenced query triples of nonnegative integer offsets, lengths, and ranks. Require at least two inputs and at least as many queries as inputs. Normalize input keys to insertion order. Clamp length by the remaining input cardinality before adding the offset, avoiding overflow. Require a nonempty clamped slice and a rank below its actual cardinality. Empty, out-of-range, negative, invalid-rank or unsupported slices execute the original algorithm after temporary cleanup, preserving its warnings, errors and coercions.

Compress distinct input integers into ordered ranks using native integer comparisons. Build persistent prefix frequency trees by copying only the nodes on each inserted rank's path. Answer a slice by subtracting its starting prefix frequencies from its ending prefix frequencies, descending to the requested zero-based rank plus one for ascending order. For descending order, convert rank to actual slice length minus one minus rank; after adding one for tree selection this is actual slice length minus rank. Perform this conversion only after the rank is validated against the clamped slice length. Preserve duplicate multiplicities, integer extremes, query order and duplicate queries. Bound node growth and indexes before allocating or adding; do not increment integer endpoints or create recursive reference cycles.

Reject comments, ticks and files with line-number magic constants. Generated locals must not collide with original cells. Eager validation and additional memory require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function rangeSelections(array $values, array $queries)
{
    $out = [];
    <warning descr="Index repeated range ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.">foreach ($queries as $query) {
        $slice = array_slice($values, $query[0], $query[1]);
        sort($slice);
        $out[] = $slice[$query[2]];
    }</warning>

    return $out;
}
```

```php
<?php

function rangeSelections(array $values, array $queries)
{
    $__custosRangeKthCount = \count($values);
    if (
        $__custosRangeKthCount < 2
        || $__custosRangeKthCount === \PHP_INT_MAX
        || \count($queries) < $__custosRangeKthCount
    ) {
        unset(
            $__custosRangeKthCount,
            $__custosRangeKthKey,
            $__custosRangeKthValue,
            $__custosRangeKthValues,
            $__custosRangeKthSorted,
            $__custosRangeKthDistinct,
            $__custosRangeKthLow,
            $__custosRangeKthHigh,
            $__custosRangeKthMid,
            $__custosRangeKthRank,
            $__custosRangeKthSize,
            $__custosRangeKthDepth,
            $__custosRangeKthProbe,
            $__custosRangeKthRoots,
            $__custosRangeKthLeft,
            $__custosRangeKthRight,
            $__custosRangeKthFreq,
            $__custosRangeKthOld,
            $__custosRangeKthNode,
            $__custosRangeKthChild,
            $__custosRangeKthNew,
            $__custosRangeKthPosition,
            $__custosRangeKthClone,
            $__custosRangeKthQuery,
            $__custosRangeKthOffset,
            $__custosRangeKthLength,
            $__custosRangeKthStart,
            $__custosRangeKthEnd,
            $__custosRangeKthNeed,
            $__custosRangeKthMass,
            $__custosRangeKthResult
        );
        $out = [];
        foreach ($queries as $query) {
            $slice = array_slice($values, $query[0], $query[1]);
            sort($slice);
            $out[] = $slice[$query[2]];
        }

        return $out;
    }
    foreach ($values as $__custosRangeKthKey => $__custosRangeKthValue) {
        if (
            !\is_int($__custosRangeKthValue)
            || \ReflectionReference::fromArrayElement($values, $__custosRangeKthKey) !== null
        ) {
            unset(
                $__custosRangeKthCount,
                $__custosRangeKthKey,
                $__custosRangeKthValue,
                $__custosRangeKthValues,
                $__custosRangeKthSorted,
                $__custosRangeKthDistinct,
                $__custosRangeKthLow,
                $__custosRangeKthHigh,
                $__custosRangeKthMid,
                $__custosRangeKthRank,
                $__custosRangeKthSize,
                $__custosRangeKthDepth,
                $__custosRangeKthProbe,
                $__custosRangeKthRoots,
                $__custosRangeKthLeft,
                $__custosRangeKthRight,
                $__custosRangeKthFreq,
                $__custosRangeKthOld,
                $__custosRangeKthNode,
                $__custosRangeKthChild,
                $__custosRangeKthNew,
                $__custosRangeKthPosition,
                $__custosRangeKthClone,
                $__custosRangeKthQuery,
                $__custosRangeKthOffset,
                $__custosRangeKthLength,
                $__custosRangeKthStart,
                $__custosRangeKthEnd,
                $__custosRangeKthNeed,
                $__custosRangeKthMass,
                $__custosRangeKthResult
            );
            $out = [];
            foreach ($queries as $query) {
                $slice = array_slice($values, $query[0], $query[1]);
                sort($slice);
                $out[] = $slice[$query[2]];
            }

            return $out;
        }
    }
    foreach ($queries as $__custosRangeKthKey => $__custosRangeKthQuery) {
        if (
            !\is_array($__custosRangeKthQuery)
            || \count($__custosRangeKthQuery) !== 3
            || !\array_key_exists(0, $__custosRangeKthQuery)
            || !\array_key_exists(1, $__custosRangeKthQuery)
            || !\array_key_exists(2, $__custosRangeKthQuery)
            || !\is_int($__custosRangeKthQuery[0])
            || !\is_int($__custosRangeKthQuery[1])
            || !\is_int($__custosRangeKthQuery[2])
            || $__custosRangeKthQuery[2] < 0
            || $__custosRangeKthQuery[0] < 0
            || $__custosRangeKthQuery[1] <= 0
            || $__custosRangeKthQuery[0] >= $__custosRangeKthCount
            || \ReflectionReference::fromArrayElement($queries, $__custosRangeKthKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeKthQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeKthQuery, 1) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeKthQuery, 2) !== null
        ) {
            unset(
                $__custosRangeKthCount,
                $__custosRangeKthKey,
                $__custosRangeKthValue,
                $__custosRangeKthValues,
                $__custosRangeKthSorted,
                $__custosRangeKthDistinct,
                $__custosRangeKthLow,
                $__custosRangeKthHigh,
                $__custosRangeKthMid,
                $__custosRangeKthRank,
                $__custosRangeKthSize,
                $__custosRangeKthDepth,
                $__custosRangeKthProbe,
                $__custosRangeKthRoots,
                $__custosRangeKthLeft,
                $__custosRangeKthRight,
                $__custosRangeKthFreq,
                $__custosRangeKthOld,
                $__custosRangeKthNode,
                $__custosRangeKthChild,
                $__custosRangeKthNew,
                $__custosRangeKthPosition,
                $__custosRangeKthClone,
                $__custosRangeKthQuery,
                $__custosRangeKthOffset,
                $__custosRangeKthLength,
                $__custosRangeKthStart,
                $__custosRangeKthEnd,
                $__custosRangeKthNeed,
                $__custosRangeKthMass,
                $__custosRangeKthResult
            );
            $out = [];
            foreach ($queries as $query) {
                $slice = array_slice($values, $query[0], $query[1]);
                sort($slice);
                $out[] = $slice[$query[2]];
            }

            return $out;
        }
        $__custosRangeKthOffset = $__custosRangeKthQuery[0];
        $__custosRangeKthLength = $__custosRangeKthQuery[1];
        if ($__custosRangeKthLength > $__custosRangeKthCount - $__custosRangeKthOffset) {
            $__custosRangeKthLength = $__custosRangeKthCount - $__custosRangeKthOffset;
        }
        if ($__custosRangeKthQuery[2] >= $__custosRangeKthLength) {
            unset(
                $__custosRangeKthCount,
                $__custosRangeKthKey,
                $__custosRangeKthValue,
                $__custosRangeKthValues,
                $__custosRangeKthSorted,
                $__custosRangeKthDistinct,
                $__custosRangeKthLow,
                $__custosRangeKthHigh,
                $__custosRangeKthMid,
                $__custosRangeKthRank,
                $__custosRangeKthSize,
                $__custosRangeKthDepth,
                $__custosRangeKthProbe,
                $__custosRangeKthRoots,
                $__custosRangeKthLeft,
                $__custosRangeKthRight,
                $__custosRangeKthFreq,
                $__custosRangeKthOld,
                $__custosRangeKthNode,
                $__custosRangeKthChild,
                $__custosRangeKthNew,
                $__custosRangeKthPosition,
                $__custosRangeKthClone,
                $__custosRangeKthQuery,
                $__custosRangeKthOffset,
                $__custosRangeKthLength,
                $__custosRangeKthStart,
                $__custosRangeKthEnd,
                $__custosRangeKthNeed,
                $__custosRangeKthMass,
                $__custosRangeKthResult
            );
            $out = [];
            foreach ($queries as $query) {
                $slice = array_slice($values, $query[0], $query[1]);
                sort($slice);
                $out[] = $slice[$query[2]];
            }

            return $out;
        }
    }
    $__custosRangeKthValues = \array_values($values);
    $__custosRangeKthSorted = $__custosRangeKthValues;
    \sort($__custosRangeKthSorted, \SORT_REGULAR);
    $__custosRangeKthDistinct = array();
    foreach ($__custosRangeKthSorted as $__custosRangeKthValue) {
        if (
            $__custosRangeKthDistinct === array()
            || $__custosRangeKthDistinct[\count($__custosRangeKthDistinct) - 1] !== $__custosRangeKthValue
        ) {
            $__custosRangeKthDistinct[] = $__custosRangeKthValue;
        }
    }
    unset($__custosRangeKthSorted);
    $__custosRangeKthSize = \count($__custosRangeKthDistinct);
    $__custosRangeKthDepth = 1;
    for ($__custosRangeKthProbe = $__custosRangeKthSize; $__custosRangeKthProbe > 1; $__custosRangeKthProbe = \intdiv(
        $__custosRangeKthProbe,
        2
    ) + $__custosRangeKthProbe % 2) {
        $__custosRangeKthDepth++;
    }
    if ($__custosRangeKthCount > \intdiv(\PHP_INT_MAX - 1, $__custosRangeKthDepth)) {
        unset(
            $__custosRangeKthCount,
            $__custosRangeKthKey,
            $__custosRangeKthValue,
            $__custosRangeKthValues,
            $__custosRangeKthSorted,
            $__custosRangeKthDistinct,
            $__custosRangeKthLow,
            $__custosRangeKthHigh,
            $__custosRangeKthMid,
            $__custosRangeKthRank,
            $__custosRangeKthSize,
            $__custosRangeKthDepth,
            $__custosRangeKthProbe,
            $__custosRangeKthRoots,
            $__custosRangeKthLeft,
            $__custosRangeKthRight,
            $__custosRangeKthFreq,
            $__custosRangeKthOld,
            $__custosRangeKthNode,
            $__custosRangeKthChild,
            $__custosRangeKthNew,
            $__custosRangeKthPosition,
            $__custosRangeKthClone,
            $__custosRangeKthQuery,
            $__custosRangeKthOffset,
            $__custosRangeKthLength,
            $__custosRangeKthStart,
            $__custosRangeKthEnd,
            $__custosRangeKthNeed,
            $__custosRangeKthMass,
            $__custosRangeKthResult
        );
        $out = [];
        foreach ($queries as $query) {
            $slice = array_slice($values, $query[0], $query[1]);
            sort($slice);
            $out[] = $slice[$query[2]];
        }

        return $out;
    }
    $__custosRangeKthLeft = array(0);
    $__custosRangeKthRight = array(0);
    $__custosRangeKthFreq = array(0);
    $__custosRangeKthRoots = array(0);
    $__custosRangeKthClone = static function ($__custosRangeKthOld) use (
        &$__custosRangeKthLeft,
        &$__custosRangeKthRight,
        &$__custosRangeKthFreq
    ) {
        $__custosRangeKthNew = \count($__custosRangeKthFreq);
        $__custosRangeKthLeft[] = $__custosRangeKthLeft[$__custosRangeKthOld];
        $__custosRangeKthRight[] = $__custosRangeKthRight[$__custosRangeKthOld];
        $__custosRangeKthFreq[] = $__custosRangeKthFreq[$__custosRangeKthOld] + 1;

        return $__custosRangeKthNew;
    };
    foreach ($__custosRangeKthValues as $__custosRangeKthValue) {
        $__custosRangeKthLow = 0;
        $__custosRangeKthHigh = $__custosRangeKthSize;
        while ($__custosRangeKthLow < $__custosRangeKthHigh) {
            $__custosRangeKthMid = $__custosRangeKthLow + \intdiv($__custosRangeKthHigh - $__custosRangeKthLow, 2);
            if ($__custosRangeKthDistinct[$__custosRangeKthMid] < $__custosRangeKthValue) {
                $__custosRangeKthLow = $__custosRangeKthMid + 1;
            } else {
                $__custosRangeKthHigh = $__custosRangeKthMid;
            }
        }
        $__custosRangeKthRank = $__custosRangeKthLow;
        $__custosRangeKthNode = $__custosRangeKthClone($__custosRangeKthRoots[\count($__custosRangeKthRoots) - 1]);
        $__custosRangeKthRoots[] = $__custosRangeKthNode;
        $__custosRangeKthLow = 0;
        $__custosRangeKthHigh = $__custosRangeKthSize;
        while ($__custosRangeKthHigh - $__custosRangeKthLow > 1) {
            $__custosRangeKthMid = $__custosRangeKthLow + \intdiv($__custosRangeKthHigh - $__custosRangeKthLow, 2);
            if ($__custosRangeKthRank < $__custosRangeKthMid) {
                $__custosRangeKthChild = $__custosRangeKthClone($__custosRangeKthLeft[$__custosRangeKthNode]);
                $__custosRangeKthLeft[$__custosRangeKthNode] = $__custosRangeKthChild;
                $__custosRangeKthHigh = $__custosRangeKthMid;
            } else {
                $__custosRangeKthChild = $__custosRangeKthClone($__custosRangeKthRight[$__custosRangeKthNode]);
                $__custosRangeKthRight[$__custosRangeKthNode] = $__custosRangeKthChild;
                $__custosRangeKthLow = $__custosRangeKthMid;
            }
            $__custosRangeKthNode = $__custosRangeKthChild;
        }
    }
    unset($__custosRangeKthValues, $__custosRangeKthClone);
    $__custosRangeKthResult = array();
    foreach ($queries as $__custosRangeKthQuery) {
        $__custosRangeKthOffset = $__custosRangeKthQuery[0];
        $__custosRangeKthLength = $__custosRangeKthQuery[1];
        if ($__custosRangeKthLength > $__custosRangeKthCount - $__custosRangeKthOffset) {
            $__custosRangeKthLength = $__custosRangeKthCount - $__custosRangeKthOffset;
        }
        $__custosRangeKthStart = $__custosRangeKthRoots[$__custosRangeKthOffset];
        $__custosRangeKthEnd = $__custosRangeKthRoots[$__custosRangeKthOffset + $__custosRangeKthLength];
        $__custosRangeKthNeed = $__custosRangeKthQuery[2] + 1;
        $__custosRangeKthLow = 0;
        $__custosRangeKthHigh = $__custosRangeKthSize;
        while ($__custosRangeKthHigh - $__custosRangeKthLow > 1) {
            $__custosRangeKthMid = $__custosRangeKthLow + \intdiv($__custosRangeKthHigh - $__custosRangeKthLow, 2);
            $__custosRangeKthMass = $__custosRangeKthFreq[$__custosRangeKthLeft[$__custosRangeKthEnd]] - $__custosRangeKthFreq[$__custosRangeKthLeft[$__custosRangeKthStart]];
            if ($__custosRangeKthNeed <= $__custosRangeKthMass) {
                $__custosRangeKthStart = $__custosRangeKthLeft[$__custosRangeKthStart];
                $__custosRangeKthEnd = $__custosRangeKthLeft[$__custosRangeKthEnd];
                $__custosRangeKthHigh = $__custosRangeKthMid;
            } else {
                $__custosRangeKthNeed -= $__custosRangeKthMass;
                $__custosRangeKthStart = $__custosRangeKthRight[$__custosRangeKthStart];
                $__custosRangeKthEnd = $__custosRangeKthRight[$__custosRangeKthEnd];
                $__custosRangeKthLow = $__custosRangeKthMid;
            }
        }
        $__custosRangeKthResult[] = $__custosRangeKthDistinct[$__custosRangeKthLow];
    }

    return $__custosRangeKthResult;
}
```

## Divergences

Native rule; no upstream counterpart.
