---
id: RepeatedIntervalExistenceScan
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedIntervalExistenceScan

## Summary

Sort once for interval existence: O(n*q) repeated scans can become O(n*log(n)+q*log(n)) time with O(n) auxiliary space.

## Detection

Two ordinary array parameters contain values and queries. Initialize an empty output list. For each query initialize a flag to false. Scan values; when value is greater than or equal to query element zero and less than or equal to query element one, set the flag true and break. Append the flag and return the output list. Require exact whole-function bodies, distinct ordinary locals, by-value loops without key bindings, ordinary array parameters without defaults or references, and no alternative branches or extra work. Exclude superglobals. Comments and ticks declarations prevent a quick-fix; allow strict-types declarations.

## Exceptions (no report)

Exclude loose comparisons, keyed outputs, altered update or break behavior, reference bindings, extra statements and other unrecognized shapes.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Sort once for interval existence: O(n*q) repeated scans can become O(n*log(n)+q*log(n)) time with O(n) auxiliary space.`

## Fix

On PHP 8.0 and later offer a risky guarded whole-function optimization. Do not offer a quick-fix when the file contains line-number magic constants: generated source lines could change observed results in an unrelated function. Use the indexed path only with at least two values and at least as many queries as values. Fully validate nonreferenced integer values and exact nonreferenced two-element query lists with integer bounds and no referenced cells. Normalize and sort values once; lower-bound search the inclusive lower endpoint and compare the resulting value with the inclusive upper endpoint. Reversed intervals return false. Do not increment endpoints, so integer extremes remain valid. Unsupported inputs execute the original algorithm after temporary cleanup. This improves repeated-query worst-case work; it does not promise a speedup for early-hit workloads. Extra memory and eager validation require risky-fix opt-in. Return behavior and native equality semantics remain unchanged.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function intervals(array $values, array $queries)
{
    $result = [];
    <warning descr="Sort once for interval existence: O(n*q) repeated scans can become O(n*log(n)+q*log(n)) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $count = false;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $count = true;
                break;
            }
        }
        $result[] = $count;
    }</warning>

    return $result;
}
```

```php
<?php

function intervals(array $values, array $queries)
{
    $__custosIntervalExistsCount = \count($values);
    if ($__custosIntervalExistsCount < 2 || \count($queries) < $__custosIntervalExistsCount) {
        unset(
            $__custosIntervalExistsCount,
            $__custosIntervalExistsKey,
            $__custosIntervalExistsValue,
            $__custosIntervalExistsSorted,
            $__custosIntervalExistsLower,
            $__custosIntervalExistsIndex,
            $__custosIntervalExistsQueryKey,
            $__custosIntervalExistsQuery,
            $__custosIntervalExistsResult
        );
        $result = [];
        foreach ($queries as $query) {
            $count = false;
            foreach ($values as $value) {
                if ($value >= $query[0] && $value <= $query[1]) {
                    $count = true;
                    break;
                }
            }
            $result[] = $count;
        }

        return $result;
    }
    foreach ($values as $__custosIntervalExistsKey => $__custosIntervalExistsValue) {
        if (
            !\is_int($__custosIntervalExistsValue)
            || \ReflectionReference::fromArrayElement($values, $__custosIntervalExistsKey) !== null
        ) {
            unset(
                $__custosIntervalExistsCount,
                $__custosIntervalExistsKey,
                $__custosIntervalExistsValue,
                $__custosIntervalExistsSorted,
                $__custosIntervalExistsLower,
                $__custosIntervalExistsIndex,
                $__custosIntervalExistsQueryKey,
                $__custosIntervalExistsQuery,
                $__custosIntervalExistsResult
            );
            $result = [];
            foreach ($queries as $query) {
                $count = false;
                foreach ($values as $value) {
                    if ($value >= $query[0] && $value <= $query[1]) {
                        $count = true;
                        break;
                    }
                }
                $result[] = $count;
            }

            return $result;
        }
    }
    $__custosIntervalExistsSorted = \array_values($values);
    \sort($__custosIntervalExistsSorted);
    $__custosIntervalExistsLower = static function (
        array $__custosIntervalExistsItems,
        int $__custosIntervalExistsNeedle
    ) {
        $__custosIntervalExistsLeft = 0;
        $__custosIntervalExistsRight = \count($__custosIntervalExistsItems);
        while ($__custosIntervalExistsLeft < $__custosIntervalExistsRight) {
            $__custosIntervalExistsMiddle = $__custosIntervalExistsLeft + \intdiv(
                $__custosIntervalExistsRight - $__custosIntervalExistsLeft,
                2
            );
            if ($__custosIntervalExistsItems[$__custosIntervalExistsMiddle] < $__custosIntervalExistsNeedle) {
                $__custosIntervalExistsLeft = $__custosIntervalExistsMiddle + 1;
            } else {
                $__custosIntervalExistsRight = $__custosIntervalExistsMiddle;
            }
        }

        return $__custosIntervalExistsLeft;
    };
    $__custosIntervalExistsResult = array();
    foreach ($queries as $__custosIntervalExistsQueryKey => $__custosIntervalExistsQuery) {
        if (
            !\is_array($__custosIntervalExistsQuery)
            || \count($__custosIntervalExistsQuery) !== 2
            || !\array_key_exists(0, $__custosIntervalExistsQuery)
            || !\array_key_exists(1, $__custosIntervalExistsQuery)
            || !\is_int($__custosIntervalExistsQuery[0])
            || !\is_int($__custosIntervalExistsQuery[1])
            || \ReflectionReference::fromArrayElement($queries, $__custosIntervalExistsQueryKey) !== null
            || \ReflectionReference::fromArrayElement($__custosIntervalExistsQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosIntervalExistsQuery, 1) !== null
        ) {
            unset(
                $__custosIntervalExistsCount,
                $__custosIntervalExistsKey,
                $__custosIntervalExistsValue,
                $__custosIntervalExistsSorted,
                $__custosIntervalExistsLower,
                $__custosIntervalExistsIndex,
                $__custosIntervalExistsQueryKey,
                $__custosIntervalExistsQuery,
                $__custosIntervalExistsResult
            );
            $result = [];
            foreach ($queries as $query) {
                $count = false;
                foreach ($values as $value) {
                    if ($value >= $query[0] && $value <= $query[1]) {
                        $count = true;
                        break;
                    }
                }
                $result[] = $count;
            }

            return $result;
        }
        if ($__custosIntervalExistsQuery[0] > $__custosIntervalExistsQuery[1]) {
            $__custosIntervalExistsResult[] = false;
            continue;
        }
        $__custosIntervalExistsIndex = $__custosIntervalExistsLower(
            $__custosIntervalExistsSorted,
            $__custosIntervalExistsQuery[0]
        );
        $__custosIntervalExistsResult[] = $__custosIntervalExistsIndex < $__custosIntervalExistsCount && $__custosIntervalExistsSorted[$__custosIntervalExistsIndex] <= $__custosIntervalExistsQuery[1];
    }

    return $__custosIntervalExistsResult;
}
```

## Divergences

Native rule; no upstream counterpart.
