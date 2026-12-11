---
id: RepeatedNearestValueScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedNearestValueScan

## Summary

Sort integer candidates once and inspect the neighboring values for each query. O(n*q) repeated scans can become O((n+q) log n) time with O(n) auxiliary space, excluding output.

## Detection

A complete function, method, or block closure has ordinary values-array and queries-array parameters. Its three statements initialize an empty result array, traverse queries by value without a key binding, and return the result.

Each query initializes a distinct best value to null and a distinct distance to the resolved global PHP_INT_MAX constant. A by-value value loop then assigns the resolved global abs of value minus query or query minus value to a distinct candidate-distance local. Its only other statement tests candidate distance strictly less than best distance and, in that order, assigns best distance from candidate distance and best value from the current value. Append the best value to the result after the value loop.

Alternatively, the value loop consists only of the update condition, with the same resolved absolute difference written directly on the left of the strict comparison and again in the distance assignment. No candidate-distance temporary is present in that form. Both calls must use the same subtraction direction, either value minus query or query minus value, without added work.

All algorithm variable roles are distinct ordinary cells (eight in the temporary form, seven in the inline form). Exclude references, default or variadic parameters, reference returns, superglobals, the reserved this variable, key bindings, alternative branches, added effects, and altered comparison or assignment order. Closure captures cannot refer to algorithm roles or use references. Calls use one ordinary positional argument without unpacking or reference syntax.

## Exceptions (no report)

Other shapes, custom absolute-value functions, shadowed initial constants, nonstrict updates, mixed subtraction directions between repeated calls, extra work, or different returned values are excluded. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete query loop.
- Severity: warning.
- Message: `Sort nearest-value candidates once: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.`

Here n counts values and q counts queries. The modeled fast path uses constant-cost integer comparisons.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-body replacement when there are no body comments, ticks, or explicit line-number constants in the file. Preserve the callable declaration and captures. Use the original body for fewer than two values or fewer queries than values.

Require every value and query to be a nonreferenced integer between negative and positive intdiv(PHP_INT_MAX, 4), inclusive. This bound keeps candidate differences and distances within the integer range. Unsupported values, references, or out-of-bound integers execute the original body after releasing private locals. Preserve original warnings, errors, coercions, null results, and object destruction order.

Sort a private value-and-original-ordinal list by integer value then ordinal. Retain the earliest ordinal for each distinct value. For each query, binary-search the first value at least the query, then inspect its predecessor and successor when present. Choose the smaller distance; equal distances choose the smaller original ordinal. This preserves the first original occurrence on ties, including ties between distinct values and repeated candidates. Return values rather than sorted positions, and retain query order and multiplicity.

Use midpoint left plus half the remaining distance. Compare integer values and ordinals without subtracting them in the sorting comparator. Generated locals do not collide with source locals or captures. No global helper or recursive reference cycle is introduced. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no restriction. Quick-fixes require PHP 8.0 or newer.

## Examples

```php
<?php

function nearest_values(array $values, array $queries)
{
    $out = [];
    <warning descr="Sort nearest-value candidates once: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $best = null;
        $distance = PHP_INT_MAX;
        foreach ($values as $value) {
            $candidate = abs($value - $query);
            if ($candidate < $distance) {
                $distance = $candidate;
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

function nearest_values(array $values, array $queries)
{
    $__custosNearestCount = \count($values);
    if ($__custosNearestCount < 2 || \count($queries) < $__custosNearestCount) {
        unset(
            $__custosNearestCount,
            $__custosNearestBound,
            $__custosNearestRows,
            $__custosNearestOrdinal,
            $__custosNearestKey,
            $__custosNearestValue,
            $__custosNearestQuery,
            $__custosNearestA,
            $__custosNearestB,
            $__custosNearestSorted,
            $__custosNearestSize,
            $__custosNearestRow,
            $__custosNearestResult,
            $__custosNearestLow,
            $__custosNearestHigh,
            $__custosNearestMid,
            $__custosNearestBest,
            $__custosNearestLeft,
            $__custosNearestRight,
            $__custosNearestLeftDistance,
            $__custosNearestRightDistance
        );
        $out = [];
        foreach ($queries as $query) {
            $best = null;
            $distance = PHP_INT_MAX;
            foreach ($values as $value) {
                $candidate = abs($value - $query);
                if ($candidate < $distance) {
                    $distance = $candidate;
                    $best = $value;
                }
            }
            $out[] = $best;
        }

        return $out;
    }
    $__custosNearestBound = \intdiv(\PHP_INT_MAX, 4);
    $__custosNearestRows = array();
    $__custosNearestOrdinal = 0;
    foreach ($values as $__custosNearestKey => $__custosNearestValue) {
        if (
            !\is_int($__custosNearestValue)
            || $__custosNearestValue < -$__custosNearestBound
            || $__custosNearestValue > $__custosNearestBound
            || \ReflectionReference::fromArrayElement($values, $__custosNearestKey) !== null
        ) {
            unset(
                $__custosNearestCount,
                $__custosNearestBound,
                $__custosNearestRows,
                $__custosNearestOrdinal,
                $__custosNearestKey,
                $__custosNearestValue,
                $__custosNearestQuery,
                $__custosNearestA,
                $__custosNearestB,
                $__custosNearestSorted,
                $__custosNearestSize,
                $__custosNearestRow,
                $__custosNearestResult,
                $__custosNearestLow,
                $__custosNearestHigh,
                $__custosNearestMid,
                $__custosNearestBest,
                $__custosNearestLeft,
                $__custosNearestRight,
                $__custosNearestLeftDistance,
                $__custosNearestRightDistance
            );
            $out = [];
            foreach ($queries as $query) {
                $best = null;
                $distance = PHP_INT_MAX;
                foreach ($values as $value) {
                    $candidate = abs($value - $query);
                    if ($candidate < $distance) {
                        $distance = $candidate;
                        $best = $value;
                    }
                }
                $out[] = $best;
            }

            return $out;
        }
        $__custosNearestRows[] = array($__custosNearestValue, $__custosNearestOrdinal);
        $__custosNearestOrdinal++;
    }
    foreach ($queries as $__custosNearestKey => $__custosNearestQuery) {
        if (
            !\is_int($__custosNearestQuery)
            || $__custosNearestQuery < -$__custosNearestBound
            || $__custosNearestQuery > $__custosNearestBound
            || \ReflectionReference::fromArrayElement($queries, $__custosNearestKey) !== null
        ) {
            unset(
                $__custosNearestCount,
                $__custosNearestBound,
                $__custosNearestRows,
                $__custosNearestOrdinal,
                $__custosNearestKey,
                $__custosNearestValue,
                $__custosNearestQuery,
                $__custosNearestA,
                $__custosNearestB,
                $__custosNearestSorted,
                $__custosNearestSize,
                $__custosNearestRow,
                $__custosNearestResult,
                $__custosNearestLow,
                $__custosNearestHigh,
                $__custosNearestMid,
                $__custosNearestBest,
                $__custosNearestLeft,
                $__custosNearestRight,
                $__custosNearestLeftDistance,
                $__custosNearestRightDistance
            );
            $out = [];
            foreach ($queries as $query) {
                $best = null;
                $distance = PHP_INT_MAX;
                foreach ($values as $value) {
                    $candidate = abs($value - $query);
                    if ($candidate < $distance) {
                        $distance = $candidate;
                        $best = $value;
                    }
                }
                $out[] = $best;
            }

            return $out;
        }
    }
    \usort(
        $__custosNearestRows,
        static function (
            array $__custosNearestA,
            array $__custosNearestB
        ) { return ($__custosNearestA[0] <=> $__custosNearestB[0]) ?: ($__custosNearestA[1] <=> $__custosNearestB[1]); }
    );
    $__custosNearestSorted = array();
    $__custosNearestSize = 0;
    foreach ($__custosNearestRows as $__custosNearestRow) {
        if (
            $__custosNearestSize === 0
            || $__custosNearestRow[0] !== $__custosNearestSorted[$__custosNearestSize - 1][0]
        ) {
            $__custosNearestSorted[] = $__custosNearestRow;
            $__custosNearestSize++;
        }
    }
    unset($__custosNearestRows);
    $__custosNearestResult = array();
    foreach ($queries as $__custosNearestQuery) {
        $__custosNearestLow = 0;
        $__custosNearestHigh = $__custosNearestSize;
        while ($__custosNearestLow < $__custosNearestHigh) {
            $__custosNearestMid = $__custosNearestLow + \intdiv($__custosNearestHigh - $__custosNearestLow, 2);
            if ($__custosNearestSorted[$__custosNearestMid][0] < $__custosNearestQuery) {
                $__custosNearestLow = $__custosNearestMid + 1;
            } else {
                $__custosNearestHigh = $__custosNearestMid;
            }
        }
        if ($__custosNearestLow === 0) {
            $__custosNearestBest = $__custosNearestSorted[0];
        } elseif ($__custosNearestLow === $__custosNearestSize) {
            $__custosNearestBest = $__custosNearestSorted[$__custosNearestSize - 1];
        } else {
            $__custosNearestLeft = $__custosNearestSorted[$__custosNearestLow - 1];
            $__custosNearestRight = $__custosNearestSorted[$__custosNearestLow];
            $__custosNearestLeftDistance = $__custosNearestQuery - $__custosNearestLeft[0];
            $__custosNearestRightDistance = $__custosNearestRight[0] - $__custosNearestQuery;
            if (
                $__custosNearestLeftDistance < $__custosNearestRightDistance
                || ($__custosNearestLeftDistance === $__custosNearestRightDistance && $__custosNearestLeft[1] < $__custosNearestRight[1])
            ) {
                $__custosNearestBest = $__custosNearestLeft;
            } else {
                $__custosNearestBest = $__custosNearestRight;
            }
        }
        $__custosNearestResult[] = $__custosNearestBest[0];
    }

    return $__custosNearestResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
