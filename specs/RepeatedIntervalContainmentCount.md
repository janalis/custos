---
id: RepeatedIntervalContainmentCount
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedIntervalContainmentCount

## Summary

Sort interval endpoints once instead of scanning every interval for each inclusive containment query. Two binary searches replace O(n*q) repeated scans with O((n+q) log(n+q)) time and O(n+q) auxiliary space, excluding output.

## Detection

A complete function, method, or block closure has two ordinary array parameters: intervals followed by queries. Its body initializes an empty result array, traverses queries by value without a key binding, and returns the result. Each query initializes an ordinary counter to decimal zero, traverses intervals by value without a key binding, and appends the counter.

The interval loop contains only an if with the exact short-circuit condition interval index zero greater than or equal to query index zero, followed by interval index one less than or equal to query index one. Its body increments the counter by one. There are no alternative branches. Offsets use ordinary square brackets and decimal integer zero or one. All six variable roles are distinct ordinary cells. Parameters have no references, defaults, or variadics; the callable does not return by reference. Closure captures cannot refer to those roles or use reference capture.

## Exceptions (no report)

Exclude different bodies, endpoint indexes, comparison or boolean operators, reordered comparisons, reference iteration, shared roles, superglobals, the reserved this variable, and added effects. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete outer query loop.
- Severity: warning.
- Message: `Sweep sorted endpoints for containment counts: O(n*q) scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.`

Here n counts intervals and q counts queries. Integer comparisons have constant modeled cost.

## Fix

From PHP 8.0, offer an explicitly risky whole-body replacement when there are no body comments, ticks, or explicit line-number constants in the file. Preserve the callable declaration, modifiers, parameters, captures, and return type. Use the original body for fewer than two intervals, fewer queries than intervals, or an interval count below the integer bit length of the query count. The last threshold avoids sorting an enormous query set for a tiny interval set. Reject an interval count at the platform integer maximum before allocating an extra Fenwick slot.

Require every interval and query to be an ordinary two-entry array with exactly indexes zero and one, integer endpoints, and start less than or equal to end. Neither outer elements nor endpoints may be references. Validate all tuples before sorting. Unsupported or reversed tuples execute the original body after releasing generated locals; a reversed query must not become zero because the original condition can still match broad intervals.

Sort a private interval list by descending start, and sort private queries by descending start while retaining each original ordinal. Compress a sorted list of interval ends into distinct integer ranks. For each query, insert every interval whose start is at least the query start into a Fenwick frequency tree, then count inserted ends at most the query end. Restore results to original query order. Duplicate intervals and inclusive endpoints retain their multiplicities.

Use safe binary-search midpoints and integer comparisons without subtracting endpoints. Fenwick updates check the remaining index distance before advancing, and prefix queries descend by low bits. End-rank storage has one extra slot only after verifying that addition fits. Frequency totals never exceed the actual interval cardinality. No endpoint is incremented or decremented, so both platform integer extremes are supported. The sweep introduces no reference cycle or global helper.

No global helper is introduced. Private names do not collide with original locals or captures. Fallback retains original short-circuit evaluation, warnings, errors, coercions, and object destruction order. Additional storage and changed validation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function containment_counts(array $intervals, array $queries)
{
    $result = [];
    <warning descr="Sweep sorted endpoints for containment counts: O(n*q) scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach ($intervals as $interval) {
            if ($interval[0] >= $query[0] && $interval[1] <= $query[1]) {
                ++$count;
            }
        }
        $result[] = $count;
    }</warning>

    return $result;
}
```

```php
<?php

function containment_counts(array $intervals, array $queries)
{
    $__custosContainmentCount = \count($intervals);
    $__custosContainmentQueryCount = \count($queries);
    if (
        $__custosContainmentCount < 2
        || $__custosContainmentQueryCount < $__custosContainmentCount
        || $__custosContainmentCount === \PHP_INT_MAX
    ) {
        unset(
            $__custosContainmentCount,
            $__custosContainmentQueryCount,
            $__custosContainmentBits,
            $__custosContainmentBound,
            $__custosContainmentKey,
            $__custosContainmentRow,
            $__custosContainmentRows,
            $__custosContainmentEnds,
            $__custosContainmentCompressed,
            $__custosContainmentRanks,
            $__custosContainmentCompare,
            $__custosContainmentQueries,
            $__custosContainmentQueryKey,
            $__custosContainmentQuery,
            $__custosContainmentOrdinal,
            $__custosContainmentLower,
            $__custosContainmentUpper,
            $__custosContainmentTree,
            $__custosContainmentAt,
            $__custosContainmentIndex,
            $__custosContainmentStep,
            $__custosContainmentSum,
            $__custosContainmentResult,
            $__custosContainmentEnd,
            $__custosContainmentItems,
            $__custosContainmentNeedle,
            $__custosContainmentLeft,
            $__custosContainmentRight,
            $__custosContainmentMiddle,
            $__custosContainmentA,
            $__custosContainmentB
        );
        $result = [];
        foreach ($queries as $query) {
            $count = 0;
            foreach ($intervals as $interval) {
                if ($interval[0] >= $query[0] && $interval[1] <= $query[1]) {
                    ++$count;
                }
            }
            $result[] = $count;
        }

        return $result;
    }
    $__custosContainmentBits = 0;
    $__custosContainmentBound = $__custosContainmentQueryCount;
    while ($__custosContainmentBound > 0) {
        $__custosContainmentBits++;
        $__custosContainmentBound = \intdiv($__custosContainmentBound, 2);
    }
    if ($__custosContainmentCount < $__custosContainmentBits) {
        unset(
            $__custosContainmentCount,
            $__custosContainmentQueryCount,
            $__custosContainmentBits,
            $__custosContainmentBound,
            $__custosContainmentKey,
            $__custosContainmentRow,
            $__custosContainmentRows,
            $__custosContainmentEnds,
            $__custosContainmentCompressed,
            $__custosContainmentRanks,
            $__custosContainmentCompare,
            $__custosContainmentQueries,
            $__custosContainmentQueryKey,
            $__custosContainmentQuery,
            $__custosContainmentOrdinal,
            $__custosContainmentLower,
            $__custosContainmentUpper,
            $__custosContainmentTree,
            $__custosContainmentAt,
            $__custosContainmentIndex,
            $__custosContainmentStep,
            $__custosContainmentSum,
            $__custosContainmentResult,
            $__custosContainmentEnd,
            $__custosContainmentItems,
            $__custosContainmentNeedle,
            $__custosContainmentLeft,
            $__custosContainmentRight,
            $__custosContainmentMiddle,
            $__custosContainmentA,
            $__custosContainmentB
        );
        $result = [];
        foreach ($queries as $query) {
            $count = 0;
            foreach ($intervals as $interval) {
                if ($interval[0] >= $query[0] && $interval[1] <= $query[1]) {
                    ++$count;
                }
            }
            $result[] = $count;
        }

        return $result;
    }
    $__custosContainmentRows = array();
    $__custosContainmentEnds = array();
    foreach ($intervals as $__custosContainmentKey => $__custosContainmentRow) {
        if (
            !\is_array($__custosContainmentRow)
            || \count($__custosContainmentRow) !== 2
            || !\array_key_exists(0, $__custosContainmentRow)
            || !\array_key_exists(1, $__custosContainmentRow)
            || !\is_int($__custosContainmentRow[0])
            || !\is_int($__custosContainmentRow[1])
            || $__custosContainmentRow[0] > $__custosContainmentRow[1]
            || \ReflectionReference::fromArrayElement($intervals, $__custosContainmentKey) !== null
            || \ReflectionReference::fromArrayElement($__custosContainmentRow, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosContainmentRow, 1) !== null
        ) {
            unset(
                $__custosContainmentCount,
                $__custosContainmentQueryCount,
                $__custosContainmentBits,
                $__custosContainmentBound,
                $__custosContainmentKey,
                $__custosContainmentRow,
                $__custosContainmentRows,
                $__custosContainmentEnds,
                $__custosContainmentCompressed,
                $__custosContainmentRanks,
                $__custosContainmentCompare,
                $__custosContainmentQueries,
                $__custosContainmentQueryKey,
                $__custosContainmentQuery,
                $__custosContainmentOrdinal,
                $__custosContainmentLower,
                $__custosContainmentUpper,
                $__custosContainmentTree,
                $__custosContainmentAt,
                $__custosContainmentIndex,
                $__custosContainmentStep,
                $__custosContainmentSum,
                $__custosContainmentResult,
                $__custosContainmentEnd,
                $__custosContainmentItems,
                $__custosContainmentNeedle,
                $__custosContainmentLeft,
                $__custosContainmentRight,
                $__custosContainmentMiddle,
                $__custosContainmentA,
                $__custosContainmentB
            );
            $result = [];
            foreach ($queries as $query) {
                $count = 0;
                foreach ($intervals as $interval) {
                    if ($interval[0] >= $query[0] && $interval[1] <= $query[1]) {
                        ++$count;
                    }
                }
                $result[] = $count;
            }

            return $result;
        }
        $__custosContainmentRows[] = array($__custosContainmentRow[0], $__custosContainmentRow[1]);
        $__custosContainmentEnds[] = $__custosContainmentRow[1];
    }
    $__custosContainmentQueries = array();
    $__custosContainmentOrdinal = 0;
    foreach ($queries as $__custosContainmentQueryKey => $__custosContainmentQuery) {
        if (
            !\is_array($__custosContainmentQuery)
            || \count($__custosContainmentQuery) !== 2
            || !\array_key_exists(0, $__custosContainmentQuery)
            || !\array_key_exists(1, $__custosContainmentQuery)
            || !\is_int($__custosContainmentQuery[0])
            || !\is_int($__custosContainmentQuery[1])
            || $__custosContainmentQuery[0] > $__custosContainmentQuery[1]
            || \ReflectionReference::fromArrayElement($queries, $__custosContainmentQueryKey) !== null
            || \ReflectionReference::fromArrayElement($__custosContainmentQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosContainmentQuery, 1) !== null
        ) {
            unset(
                $__custosContainmentCount,
                $__custosContainmentQueryCount,
                $__custosContainmentBits,
                $__custosContainmentBound,
                $__custosContainmentKey,
                $__custosContainmentRow,
                $__custosContainmentRows,
                $__custosContainmentEnds,
                $__custosContainmentCompressed,
                $__custosContainmentRanks,
                $__custosContainmentCompare,
                $__custosContainmentQueries,
                $__custosContainmentQueryKey,
                $__custosContainmentQuery,
                $__custosContainmentOrdinal,
                $__custosContainmentLower,
                $__custosContainmentUpper,
                $__custosContainmentTree,
                $__custosContainmentAt,
                $__custosContainmentIndex,
                $__custosContainmentStep,
                $__custosContainmentSum,
                $__custosContainmentResult,
                $__custosContainmentEnd,
                $__custosContainmentItems,
                $__custosContainmentNeedle,
                $__custosContainmentLeft,
                $__custosContainmentRight,
                $__custosContainmentMiddle,
                $__custosContainmentA,
                $__custosContainmentB
            );
            $result = [];
            foreach ($queries as $query) {
                $count = 0;
                foreach ($intervals as $interval) {
                    if ($interval[0] >= $query[0] && $interval[1] <= $query[1]) {
                        ++$count;
                    }
                }
                $result[] = $count;
            }

            return $result;
        }
        $__custosContainmentQueries[] = array(
            $__custosContainmentQuery[0],
            $__custosContainmentQuery[1],
            $__custosContainmentOrdinal
        );
        $__custosContainmentOrdinal++;
    }
    \sort($__custosContainmentEnds);
    $__custosContainmentCompressed = array();
    $__custosContainmentRanks = 0;
    foreach ($__custosContainmentEnds as $__custosContainmentEnd) {
        if (
            $__custosContainmentRanks === 0
            || $__custosContainmentEnd !== $__custosContainmentCompressed[$__custosContainmentRanks - 1]
        ) {
            $__custosContainmentCompressed[] = $__custosContainmentEnd;
            $__custosContainmentRanks++;
        }
    }
    unset($__custosContainmentEnds);
    $__custosContainmentCompare = static function (
        array $__custosContainmentA,
        array $__custosContainmentB
    ) { return $__custosContainmentB[0] <=> $__custosContainmentA[0]; };
    \usort($__custosContainmentRows, $__custosContainmentCompare);
    \usort($__custosContainmentQueries, $__custosContainmentCompare);
    $__custosContainmentLower = static function (array $__custosContainmentItems, int $__custosContainmentNeedle) {
        $__custosContainmentLeft = 0;
        $__custosContainmentRight = \count($__custosContainmentItems);
        while ($__custosContainmentLeft < $__custosContainmentRight) {
            $__custosContainmentMiddle = $__custosContainmentLeft + \intdiv(
                $__custosContainmentRight - $__custosContainmentLeft,
                2
            );
            if ($__custosContainmentItems[$__custosContainmentMiddle] < $__custosContainmentNeedle) {
                $__custosContainmentLeft = $__custosContainmentMiddle + 1;
            } else {
                $__custosContainmentRight = $__custosContainmentMiddle;
            }
        }

        return $__custosContainmentLeft;
    };
    $__custosContainmentUpper = static function (array $__custosContainmentItems, int $__custosContainmentNeedle) {
        $__custosContainmentLeft = 0;
        $__custosContainmentRight = \count($__custosContainmentItems);
        while ($__custosContainmentLeft < $__custosContainmentRight) {
            $__custosContainmentMiddle = $__custosContainmentLeft + \intdiv(
                $__custosContainmentRight - $__custosContainmentLeft,
                2
            );
            if ($__custosContainmentItems[$__custosContainmentMiddle] <= $__custosContainmentNeedle) {
                $__custosContainmentLeft = $__custosContainmentMiddle + 1;
            } else {
                $__custosContainmentRight = $__custosContainmentMiddle;
            }
        }

        return $__custosContainmentLeft;
    };
    $__custosContainmentTree = \array_fill(0, $__custosContainmentRanks + 1, 0);
    $__custosContainmentResult = \array_fill(0, $__custosContainmentQueryCount, 0);
    $__custosContainmentAt = 0;
    foreach ($__custosContainmentQueries as $__custosContainmentQuery) {
        while (
            $__custosContainmentAt < $__custosContainmentCount
            && $__custosContainmentRows[$__custosContainmentAt][0] >= $__custosContainmentQuery[0]
        ) {
            $__custosContainmentIndex = $__custosContainmentLower(
                $__custosContainmentCompressed,
                $__custosContainmentRows[$__custosContainmentAt][1]
            ) + 1;
            while ($__custosContainmentIndex <= $__custosContainmentRanks) {
                $__custosContainmentTree[$__custosContainmentIndex]++;
                $__custosContainmentStep = $__custosContainmentIndex & (-$__custosContainmentIndex);
                if ($__custosContainmentStep > $__custosContainmentRanks - $__custosContainmentIndex) {
                    break;
                }
                $__custosContainmentIndex += $__custosContainmentStep;
            }
            $__custosContainmentAt++;
        }
        $__custosContainmentSum = 0;
        $__custosContainmentIndex = $__custosContainmentUpper(
            $__custosContainmentCompressed,
            $__custosContainmentQuery[1]
        );
        while ($__custosContainmentIndex > 0) {
            $__custosContainmentSum += $__custosContainmentTree[$__custosContainmentIndex];
            $__custosContainmentIndex -= $__custosContainmentIndex & (-$__custosContainmentIndex);
        }
        $__custosContainmentResult[$__custosContainmentQuery[2]] = $__custosContainmentSum;
    }

    return $__custosContainmentResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
