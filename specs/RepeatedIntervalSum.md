---
id: RepeatedIntervalSum
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedIntervalSum

## Summary

Sort values once and use prefix sums with binary searches instead of scanning them for every inclusive value interval.

## Detection

A named function with ordinary, nonreference array parameters for values and queries has exactly three statements: initialize a distinct local output to an empty array, iterate queries by value without a key variable, and return the output. Each query iteration initializes a distinct local sum to integer zero, iterates values by value without a key variable, then appends the sum. The inner body only adds the current value with += when value >= query[0] && value <= query[1]. The condition, integer field keys and statement order are exact; there are no alternative branches. Values, queries, output, current query, sum and current value names differ and are not superglobals. The function does not return by reference, use variadic or default parameters, contain body comments, or run in a file using ticks.

## Exceptions (no report)

Reference or keyed iteration, alternate predicates or bounds, nonzero initial sums, alternate accumulation expressions, different append or return values and additional observable work are excluded. Arbitrary numeric coercions and overflowing sums are not assumed equivalent to checked integer prefix sums.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Sort once for interval sums: repeated scans can become expected O((n+q)*log(n)) time.`

Here n is the value count and q is the query count. The optimized path requires n at least two and q at least n. It uses O(n) auxiliary storage for sorted values and prefix sums; returned query results are output rather than auxiliary storage.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite only when there are at least two values and at least as many queries. Validate every value as a nonnegative integer with no referenced cell. Check that the whole sum fits PHP_INT_MAX before adding each value; this proves every subset and prefix sum fits an integer. Validate each query as an unreferenced array containing exactly integer keys 0 and 1, integer bounds and no referenced bound cells. Bound-key insertion order does not affect their meaning.

Sort a private positional copy with native regular integer ordering, then build checked-safe prefix sums. For each inclusive interval, find the first value at least the lower bound and the first value strictly greater than the upper bound. Subtract their prefix sums. Do not add one to the upper endpoint, so PHP_INT_MAX remains safe. Reversed bounds return integer zero. Binary-search midpoints avoid overflowing index addition. Any failed size, type, reference, shape or sum check runs the original body after generated temporary references are released, preserving original comparisons, warnings, errors, overflow and coercion behavior. Fully qualified builtin names prevent namespace shadowing. Extra storage, sorting and eager inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function intervalSums(array $values, array $queries)
{
    $result = [];
    <warning descr="Sort once for interval sums: repeated scans can become expected O((n+q)*log(n)) time.">foreach ($queries as $query) {
        $sum = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
    }</warning>

    return $result;
}
```

```php
<?php

function intervalSums(array $values, array $queries)
{
    $__custosIntervalSumLength = \count($values);
    if ($__custosIntervalSumLength < 2 || \count($queries) < $__custosIntervalSumLength) {
        unset(
            $__custosIntervalSumKey,
            $__custosIntervalSumValue,
            $__custosIntervalSumLength,
            $__custosIntervalSumTotal,
            $__custosIntervalSumSorted,
            $__custosIntervalSumPrefix,
            $__custosIntervalSumRunning,
            $__custosIntervalSumQuery,
            $__custosIntervalSumLow,
            $__custosIntervalSumHigh,
            $__custosIntervalSumLeft,
            $__custosIntervalSumRight,
            $__custosIntervalSumMid,
            $__custosIntervalSumLower,
            $__custosIntervalSumUpper,
            $__custosIntervalSumResult
        );
        $result = [];
        foreach ($queries as $query) {
            $sum = 0;
            foreach ($values as $value) {
                if ($value >= $query[0] && $value <= $query[1]) {
                    $sum += $value;
                }
            }
            $result[] = $sum;
        }

        return $result;
    }
    $__custosIntervalSumTotal = 0;
    foreach ($values as $__custosIntervalSumKey => $__custosIntervalSumValue) {
        if (
            !\is_int($__custosIntervalSumValue)
            || $__custosIntervalSumValue < 0
            || \ReflectionReference::fromArrayElement($values, $__custosIntervalSumKey) !== null
            || $__custosIntervalSumValue > \PHP_INT_MAX - $__custosIntervalSumTotal
        ) {
            unset(
                $__custosIntervalSumKey,
                $__custosIntervalSumValue,
                $__custosIntervalSumLength,
                $__custosIntervalSumTotal,
                $__custosIntervalSumSorted,
                $__custosIntervalSumPrefix,
                $__custosIntervalSumRunning,
                $__custosIntervalSumQuery,
                $__custosIntervalSumLow,
                $__custosIntervalSumHigh,
                $__custosIntervalSumLeft,
                $__custosIntervalSumRight,
                $__custosIntervalSumMid,
                $__custosIntervalSumLower,
                $__custosIntervalSumUpper,
                $__custosIntervalSumResult
            );
            $result = [];
            foreach ($queries as $query) {
                $sum = 0;
                foreach ($values as $value) {
                    if ($value >= $query[0] && $value <= $query[1]) {
                        $sum += $value;
                    }
                }
                $result[] = $sum;
            }

            return $result;
        }
        $__custosIntervalSumTotal += $__custosIntervalSumValue;
    }
    unset($__custosIntervalSumKey, $__custosIntervalSumValue);
    foreach ($queries as $__custosIntervalSumKey => $__custosIntervalSumQuery) {
        if (
            \ReflectionReference::fromArrayElement($queries, $__custosIntervalSumKey) !== null
            || !\is_array($__custosIntervalSumQuery)
            || \count($__custosIntervalSumQuery) !== 2
            || !\array_key_exists(0, $__custosIntervalSumQuery)
            || !\array_key_exists(1, $__custosIntervalSumQuery)
            || !\is_int($__custosIntervalSumQuery[0])
            || !\is_int($__custosIntervalSumQuery[1])
            || \ReflectionReference::fromArrayElement($__custosIntervalSumQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosIntervalSumQuery, 1) !== null
        ) {
            unset(
                $__custosIntervalSumKey,
                $__custosIntervalSumValue,
                $__custosIntervalSumLength,
                $__custosIntervalSumTotal,
                $__custosIntervalSumSorted,
                $__custosIntervalSumPrefix,
                $__custosIntervalSumRunning,
                $__custosIntervalSumQuery,
                $__custosIntervalSumLow,
                $__custosIntervalSumHigh,
                $__custosIntervalSumLeft,
                $__custosIntervalSumRight,
                $__custosIntervalSumMid,
                $__custosIntervalSumLower,
                $__custosIntervalSumUpper,
                $__custosIntervalSumResult
            );
            $result = [];
            foreach ($queries as $query) {
                $sum = 0;
                foreach ($values as $value) {
                    if ($value >= $query[0] && $value <= $query[1]) {
                        $sum += $value;
                    }
                }
                $result[] = $sum;
            }

            return $result;
        }
    }
    unset($__custosIntervalSumKey, $__custosIntervalSumQuery);
    $__custosIntervalSumSorted = \array_values($values);
    \sort($__custosIntervalSumSorted, \SORT_REGULAR);
    $__custosIntervalSumPrefix = array(0);
    $__custosIntervalSumRunning = 0;
    foreach ($__custosIntervalSumSorted as $__custosIntervalSumValue) {
        $__custosIntervalSumRunning += $__custosIntervalSumValue;
        $__custosIntervalSumPrefix[] = $__custosIntervalSumRunning;
    }
    $__custosIntervalSumResult = array();
    foreach ($queries as $__custosIntervalSumQuery) {
        $__custosIntervalSumLow = $__custosIntervalSumQuery[0];
        $__custosIntervalSumHigh = $__custosIntervalSumQuery[1];
        if ($__custosIntervalSumLow > $__custosIntervalSumHigh) {
            $__custosIntervalSumResult[] = 0;
            continue;
        }
        $__custosIntervalSumLeft = 0;
        $__custosIntervalSumRight = $__custosIntervalSumLength;
        while ($__custosIntervalSumLeft < $__custosIntervalSumRight) {
            $__custosIntervalSumMid = $__custosIntervalSumLeft + \intdiv(
                $__custosIntervalSumRight - $__custosIntervalSumLeft,
                2
            );
            if ($__custosIntervalSumSorted[$__custosIntervalSumMid] < $__custosIntervalSumLow) {
                $__custosIntervalSumLeft = $__custosIntervalSumMid + 1;
            } else {
                $__custosIntervalSumRight = $__custosIntervalSumMid;
            }
        }
        $__custosIntervalSumLower = $__custosIntervalSumLeft;
        $__custosIntervalSumLeft = 0;
        $__custosIntervalSumRight = $__custosIntervalSumLength;
        while ($__custosIntervalSumLeft < $__custosIntervalSumRight) {
            $__custosIntervalSumMid = $__custosIntervalSumLeft + \intdiv(
                $__custosIntervalSumRight - $__custosIntervalSumLeft,
                2
            );
            if ($__custosIntervalSumSorted[$__custosIntervalSumMid] <= $__custosIntervalSumHigh) {
                $__custosIntervalSumLeft = $__custosIntervalSumMid + 1;
            } else {
                $__custosIntervalSumRight = $__custosIntervalSumMid;
            }
        }
        $__custosIntervalSumUpper = $__custosIntervalSumLeft;
        $__custosIntervalSumResult[] = $__custosIntervalSumPrefix[$__custosIntervalSumUpper] - $__custosIntervalSumPrefix[$__custosIntervalSumLower];
    }

    return $__custosIntervalSumResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
