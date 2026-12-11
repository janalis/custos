---
id: RepeatedRangeMedian
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeMedian

## Summary

Index repeated slice middle ranks with persistent prefix frequencies instead of sorting every slice. O(q*w log w) repeated sorting can become O(n log n+q log n) time with O(n log n) auxiliary space, excluding output.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty result list, iterates over queries, assigns array_slice(values, query[0], query[1]) to a distinct local slice, globally sorts it ascending or descending with default flags, appends slice[intdiv(count(slice), 2)], and returns the result. Require exact bodies, positional resolved builtin calls, distinct ordinary locals, by-value loops without key binding, and square-bracket indexes. Exclude reference callables, reference/default/variadic parameters, reference captures, captured algorithm-role locals, superglobals and extra work.

## Exceptions (no report)

Exclude arithmetic means, different rank expressions, reversed argument roles, custom sorting, named or unpacked arguments, keyed outputs and altered algorithms.

## Report

- Range: the query loop.
- Severity: warning.
- Message: `Index repeated range middle ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.`

n is input cardinality, q is query count and w is slice cardinality. Select index floor(w/2) after the chosen sort direction; never average values. This bound concerns repeated work and does not promise every workload is faster.

## Fix

On PHP 8.0 or later offer a risky guarded whole-callable rewrite for nonreferenced integer input cells and exact nonreferenced query pairs of nonnegative integer offsets and lengths. Require at least two inputs and at least as many queries as inputs. Normalize input keys to insertion order. Clamp length by the remaining input cardinality before adding the offset, avoiding overflow. Empty, out-of-range, negative or unsupported slices execute the original algorithm after temporary cleanup, preserving its warnings, errors and coercions.

Compress distinct input integers into ordered ranks using native integer comparisons. Build persistent prefix frequency trees by copying only the nodes on each inserted rank's path. Answer a slice by subtracting its starting prefix frequencies from its ending prefix frequencies, descending to the requested occurrence. Ascending sorts select floor(w/2)+1 in one-based ascending order. Descending sorts select w-floor(w/2), after clamping the slice to its actual length. Preserve duplicate multiplicities, integer extremes, query order and duplicate queries. Bound node growth and indexes before allocating or adding; do not increment integer endpoints or create recursive reference cycles.

Reject comments, ticks and files with line-number magic constants. Generated locals must not collide with original cells. Eager validation and additional memory require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function rangeMedians(array $values, array $queries)
{
    $out = [];
    <warning descr="Index repeated range middle ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space.">foreach ($queries as $query) {
        $slice = array_slice($values, $query[0], $query[1]);
        sort($slice);
        $out[] = $slice[intdiv(count($slice), 2)];
    }</warning>

    return $out;
}
```

```php
<?php

function rangeMedians(array $values, array $queries)
{
    $__custosRangeMedianCount = \count($values);
    if (
        $__custosRangeMedianCount < 2
        || $__custosRangeMedianCount === \PHP_INT_MAX
        || \count($queries) < $__custosRangeMedianCount
    ) {
        unset(
            $__custosRangeMedianCount,
            $__custosRangeMedianKey,
            $__custosRangeMedianValue,
            $__custosRangeMedianValues,
            $__custosRangeMedianSorted,
            $__custosRangeMedianDistinct,
            $__custosRangeMedianLow,
            $__custosRangeMedianHigh,
            $__custosRangeMedianMid,
            $__custosRangeMedianRank,
            $__custosRangeMedianSize,
            $__custosRangeMedianDepth,
            $__custosRangeMedianProbe,
            $__custosRangeMedianRoots,
            $__custosRangeMedianLeft,
            $__custosRangeMedianRight,
            $__custosRangeMedianFreq,
            $__custosRangeMedianOld,
            $__custosRangeMedianNode,
            $__custosRangeMedianChild,
            $__custosRangeMedianNew,
            $__custosRangeMedianPosition,
            $__custosRangeMedianClone,
            $__custosRangeMedianQuery,
            $__custosRangeMedianOffset,
            $__custosRangeMedianLength,
            $__custosRangeMedianStart,
            $__custosRangeMedianEnd,
            $__custosRangeMedianNeed,
            $__custosRangeMedianMass,
            $__custosRangeMedianResult
        );
        $out = [];
        foreach ($queries as $query) {
            $slice = array_slice($values, $query[0], $query[1]);
            sort($slice);
            $out[] = $slice[intdiv(count($slice), 2)];
        }

        return $out;
    }
    foreach ($values as $__custosRangeMedianKey => $__custosRangeMedianValue) {
        if (
            !\is_int($__custosRangeMedianValue)
            || \ReflectionReference::fromArrayElement($values, $__custosRangeMedianKey) !== null
        ) {
            unset(
                $__custosRangeMedianCount,
                $__custosRangeMedianKey,
                $__custosRangeMedianValue,
                $__custosRangeMedianValues,
                $__custosRangeMedianSorted,
                $__custosRangeMedianDistinct,
                $__custosRangeMedianLow,
                $__custosRangeMedianHigh,
                $__custosRangeMedianMid,
                $__custosRangeMedianRank,
                $__custosRangeMedianSize,
                $__custosRangeMedianDepth,
                $__custosRangeMedianProbe,
                $__custosRangeMedianRoots,
                $__custosRangeMedianLeft,
                $__custosRangeMedianRight,
                $__custosRangeMedianFreq,
                $__custosRangeMedianOld,
                $__custosRangeMedianNode,
                $__custosRangeMedianChild,
                $__custosRangeMedianNew,
                $__custosRangeMedianPosition,
                $__custosRangeMedianClone,
                $__custosRangeMedianQuery,
                $__custosRangeMedianOffset,
                $__custosRangeMedianLength,
                $__custosRangeMedianStart,
                $__custosRangeMedianEnd,
                $__custosRangeMedianNeed,
                $__custosRangeMedianMass,
                $__custosRangeMedianResult
            );
            $out = [];
            foreach ($queries as $query) {
                $slice = array_slice($values, $query[0], $query[1]);
                sort($slice);
                $out[] = $slice[intdiv(count($slice), 2)];
            }

            return $out;
        }
    }
    foreach ($queries as $__custosRangeMedianKey => $__custosRangeMedianQuery) {
        if (
            !\is_array($__custosRangeMedianQuery)
            || \count($__custosRangeMedianQuery) !== 2
            || !\array_key_exists(0, $__custosRangeMedianQuery)
            || !\array_key_exists(1, $__custosRangeMedianQuery)
            || !\is_int($__custosRangeMedianQuery[0])
            || !\is_int($__custosRangeMedianQuery[1])
            || $__custosRangeMedianQuery[0] < 0
            || $__custosRangeMedianQuery[1] <= 0
            || $__custosRangeMedianQuery[0] >= $__custosRangeMedianCount
            || \ReflectionReference::fromArrayElement($queries, $__custosRangeMedianKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeMedianQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeMedianQuery, 1) !== null
        ) {
            unset(
                $__custosRangeMedianCount,
                $__custosRangeMedianKey,
                $__custosRangeMedianValue,
                $__custosRangeMedianValues,
                $__custosRangeMedianSorted,
                $__custosRangeMedianDistinct,
                $__custosRangeMedianLow,
                $__custosRangeMedianHigh,
                $__custosRangeMedianMid,
                $__custosRangeMedianRank,
                $__custosRangeMedianSize,
                $__custosRangeMedianDepth,
                $__custosRangeMedianProbe,
                $__custosRangeMedianRoots,
                $__custosRangeMedianLeft,
                $__custosRangeMedianRight,
                $__custosRangeMedianFreq,
                $__custosRangeMedianOld,
                $__custosRangeMedianNode,
                $__custosRangeMedianChild,
                $__custosRangeMedianNew,
                $__custosRangeMedianPosition,
                $__custosRangeMedianClone,
                $__custosRangeMedianQuery,
                $__custosRangeMedianOffset,
                $__custosRangeMedianLength,
                $__custosRangeMedianStart,
                $__custosRangeMedianEnd,
                $__custosRangeMedianNeed,
                $__custosRangeMedianMass,
                $__custosRangeMedianResult
            );
            $out = [];
            foreach ($queries as $query) {
                $slice = array_slice($values, $query[0], $query[1]);
                sort($slice);
                $out[] = $slice[intdiv(count($slice), 2)];
            }

            return $out;
        }
    }
    $__custosRangeMedianValues = \array_values($values);
    $__custosRangeMedianSorted = $__custosRangeMedianValues;
    \sort($__custosRangeMedianSorted, \SORT_REGULAR);
    $__custosRangeMedianDistinct = array();
    foreach ($__custosRangeMedianSorted as $__custosRangeMedianValue) {
        if (
            $__custosRangeMedianDistinct === array()
            || $__custosRangeMedianDistinct[\count($__custosRangeMedianDistinct) - 1] !== $__custosRangeMedianValue
        ) {
            $__custosRangeMedianDistinct[] = $__custosRangeMedianValue;
        }
    }
    unset($__custosRangeMedianSorted);
    $__custosRangeMedianSize = \count($__custosRangeMedianDistinct);
    $__custosRangeMedianDepth = 1;
    for ($__custosRangeMedianProbe = $__custosRangeMedianSize; $__custosRangeMedianProbe > 1; $__custosRangeMedianProbe = \intdiv(
        $__custosRangeMedianProbe,
        2
    ) + $__custosRangeMedianProbe % 2) {
        $__custosRangeMedianDepth++;
    }
    if ($__custosRangeMedianCount > \intdiv(\PHP_INT_MAX - 1, $__custosRangeMedianDepth)) {
        unset(
            $__custosRangeMedianCount,
            $__custosRangeMedianKey,
            $__custosRangeMedianValue,
            $__custosRangeMedianValues,
            $__custosRangeMedianSorted,
            $__custosRangeMedianDistinct,
            $__custosRangeMedianLow,
            $__custosRangeMedianHigh,
            $__custosRangeMedianMid,
            $__custosRangeMedianRank,
            $__custosRangeMedianSize,
            $__custosRangeMedianDepth,
            $__custosRangeMedianProbe,
            $__custosRangeMedianRoots,
            $__custosRangeMedianLeft,
            $__custosRangeMedianRight,
            $__custosRangeMedianFreq,
            $__custosRangeMedianOld,
            $__custosRangeMedianNode,
            $__custosRangeMedianChild,
            $__custosRangeMedianNew,
            $__custosRangeMedianPosition,
            $__custosRangeMedianClone,
            $__custosRangeMedianQuery,
            $__custosRangeMedianOffset,
            $__custosRangeMedianLength,
            $__custosRangeMedianStart,
            $__custosRangeMedianEnd,
            $__custosRangeMedianNeed,
            $__custosRangeMedianMass,
            $__custosRangeMedianResult
        );
        $out = [];
        foreach ($queries as $query) {
            $slice = array_slice($values, $query[0], $query[1]);
            sort($slice);
            $out[] = $slice[intdiv(count($slice), 2)];
        }

        return $out;
    }
    $__custosRangeMedianLeft = array(0);
    $__custosRangeMedianRight = array(0);
    $__custosRangeMedianFreq = array(0);
    $__custosRangeMedianRoots = array(0);
    $__custosRangeMedianClone = static function ($__custosRangeMedianOld) use (
        &$__custosRangeMedianLeft,
        &$__custosRangeMedianRight,
        &$__custosRangeMedianFreq
    ) {
        $__custosRangeMedianNew = \count($__custosRangeMedianFreq);
        $__custosRangeMedianLeft[] = $__custosRangeMedianLeft[$__custosRangeMedianOld];
        $__custosRangeMedianRight[] = $__custosRangeMedianRight[$__custosRangeMedianOld];
        $__custosRangeMedianFreq[] = $__custosRangeMedianFreq[$__custosRangeMedianOld] + 1;

        return $__custosRangeMedianNew;
    };
    foreach ($__custosRangeMedianValues as $__custosRangeMedianValue) {
        $__custosRangeMedianLow = 0;
        $__custosRangeMedianHigh = $__custosRangeMedianSize;
        while ($__custosRangeMedianLow < $__custosRangeMedianHigh) {
            $__custosRangeMedianMid = $__custosRangeMedianLow + \intdiv(
                $__custosRangeMedianHigh - $__custosRangeMedianLow,
                2
            );
            if ($__custosRangeMedianDistinct[$__custosRangeMedianMid] < $__custosRangeMedianValue) {
                $__custosRangeMedianLow = $__custosRangeMedianMid + 1;
            } else {
                $__custosRangeMedianHigh = $__custosRangeMedianMid;
            }
        }
        $__custosRangeMedianRank = $__custosRangeMedianLow;
        $__custosRangeMedianNode = $__custosRangeMedianClone(
            $__custosRangeMedianRoots[\count($__custosRangeMedianRoots) - 1]
        );
        $__custosRangeMedianRoots[] = $__custosRangeMedianNode;
        $__custosRangeMedianLow = 0;
        $__custosRangeMedianHigh = $__custosRangeMedianSize;
        while ($__custosRangeMedianHigh - $__custosRangeMedianLow > 1) {
            $__custosRangeMedianMid = $__custosRangeMedianLow + \intdiv(
                $__custosRangeMedianHigh - $__custosRangeMedianLow,
                2
            );
            if ($__custosRangeMedianRank < $__custosRangeMedianMid) {
                $__custosRangeMedianChild = $__custosRangeMedianClone(
                    $__custosRangeMedianLeft[$__custosRangeMedianNode]
                );
                $__custosRangeMedianLeft[$__custosRangeMedianNode] = $__custosRangeMedianChild;
                $__custosRangeMedianHigh = $__custosRangeMedianMid;
            } else {
                $__custosRangeMedianChild = $__custosRangeMedianClone(
                    $__custosRangeMedianRight[$__custosRangeMedianNode]
                );
                $__custosRangeMedianRight[$__custosRangeMedianNode] = $__custosRangeMedianChild;
                $__custosRangeMedianLow = $__custosRangeMedianMid;
            }
            $__custosRangeMedianNode = $__custosRangeMedianChild;
        }
    }
    unset($__custosRangeMedianValues, $__custosRangeMedianClone);
    $__custosRangeMedianResult = array();
    foreach ($queries as $__custosRangeMedianQuery) {
        $__custosRangeMedianOffset = $__custosRangeMedianQuery[0];
        $__custosRangeMedianLength = $__custosRangeMedianQuery[1];
        if ($__custosRangeMedianLength > $__custosRangeMedianCount - $__custosRangeMedianOffset) {
            $__custosRangeMedianLength = $__custosRangeMedianCount - $__custosRangeMedianOffset;
        }
        $__custosRangeMedianStart = $__custosRangeMedianRoots[$__custosRangeMedianOffset];
        $__custosRangeMedianEnd = $__custosRangeMedianRoots[$__custosRangeMedianOffset + $__custosRangeMedianLength];
        $__custosRangeMedianNeed = \intdiv($__custosRangeMedianLength, 2) + 1;
        $__custosRangeMedianLow = 0;
        $__custosRangeMedianHigh = $__custosRangeMedianSize;
        while ($__custosRangeMedianHigh - $__custosRangeMedianLow > 1) {
            $__custosRangeMedianMid = $__custosRangeMedianLow + \intdiv(
                $__custosRangeMedianHigh - $__custosRangeMedianLow,
                2
            );
            $__custosRangeMedianMass = $__custosRangeMedianFreq[$__custosRangeMedianLeft[$__custosRangeMedianEnd]] - $__custosRangeMedianFreq[$__custosRangeMedianLeft[$__custosRangeMedianStart]];
            if ($__custosRangeMedianNeed <= $__custosRangeMedianMass) {
                $__custosRangeMedianStart = $__custosRangeMedianLeft[$__custosRangeMedianStart];
                $__custosRangeMedianEnd = $__custosRangeMedianLeft[$__custosRangeMedianEnd];
                $__custosRangeMedianHigh = $__custosRangeMedianMid;
            } else {
                $__custosRangeMedianNeed -= $__custosRangeMedianMass;
                $__custosRangeMedianStart = $__custosRangeMedianRight[$__custosRangeMedianStart];
                $__custosRangeMedianEnd = $__custosRangeMedianRight[$__custosRangeMedianEnd];
                $__custosRangeMedianLow = $__custosRangeMedianMid;
            }
        }
        $__custosRangeMedianResult[] = $__custosRangeMedianDistinct[$__custosRangeMedianLow];
    }

    return $__custosRangeMedianResult;
}
```

## Divergences

Native rule; no upstream counterpart.
