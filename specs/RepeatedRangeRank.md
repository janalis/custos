---
id: RepeatedRangeRank
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeRank

## Summary

Answer repeated slice rank queries with an offline value sweep. Repeated slice scanning can become O((n+q) log(n+q)) time with O(n+q) auxiliary space, excluding output.

## Detection

A complete function, method, or block closure has ordinary values-array and queries-array parameters. Its three statements initialize an empty result array, traverse queries by value without a key binding, and return the result.

Each query initializes a distinct counter to decimal zero, then traverses the resolved global array_slice of values, query index zero, and query index one. The slice loop has no key binding or reference iteration. Its only statement increments the counter when the current value is strictly less than query index two. Append the counter after the slice loop. Indexes use ordinary square brackets and decimal integer offsets. Alternatively, materialize the slice in a distinct local and then traverse that local. The counter initialization and slice assignment may appear in either order, immediately before the slice loop. The local has no other use. All algorithm variable roles are distinct ordinary cells (six for direct slicing, seven when materialized).

Exclude references, defaults, variadics, reference returns, superglobals, the reserved this variable, alternative branches, changed conditions, and extra work. Closure captures cannot refer to algorithm roles or use references. The slice call has exactly three ordinary positional arguments without unpacking or reference syntax.

## Exceptions (no report)

Exclude other bodies, custom slicing functions, nonstrict comparisons, altered argument roles, keyed output, and changed slice arguments. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete query loop.
- Severity: warning.
- Message: `Sweep values once for range ranks: repeated slice scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.`

Here n counts input values and q counts queries. This bound concerns repeated work and does not promise every short-slice workload is faster.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-body replacement when there are no body comments, ticks, or explicit line-number constants in the file. Preserve the callable declaration and captures. Use the original body for fewer than two values, fewer queries than values, or an input count at the platform integer maximum before allocating an extra Fenwick slot.

Require nonreferenced integer input cells and exact nonreferenced three-entry query arrays with indexes zero, one, and two. Offset and length are nonnegative integers; the threshold is any integer. Normalize original value positions in insertion order. Clamp offsets to the input count and lengths to the remaining count before adding, avoiding overflow. Empty and out-of-range slices yield zero. Unsupported, negative, malformed, or referenced input executes the original body after private-local cleanup, retaining warnings, errors, coercions, and object destruction order.

Sort private value-and-original-position records by value, and private normalized queries by threshold while retaining original ordinals. Activate a value's position only when it is strictly below the current threshold. A Fenwick frequency tree then answers each query with prefix(end) minus prefix(start), restoring results to original query order. Duplicate values retain multiplicity and values equal to the threshold remain excluded.

Compare integer values without subtraction or threshold adjustment. Advance Fenwick updates only after checking the remaining index distance; prefix searches descend by low bits. Counts fit within the input cardinality. Generated locals do not collide with source locals or captures. No global helper or recursive reference cycle is introduced. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no restriction. Quick-fixes require PHP 8.0 or newer.

## Examples

```php
<?php

function range_ranks(array $values, array $queries)
{
    $out = [];
    <warning descr="Sweep values once for range ranks: repeated slice scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value < $query[2]) {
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

function range_ranks(array $values, array $queries)
{
    $__custosRangeRankCount = \count($values);
    $__custosRangeRankQueryCount = \count($queries);
    if (
        $__custosRangeRankCount < 2
        || $__custosRangeRankQueryCount < $__custosRangeRankCount
        || $__custosRangeRankCount === \PHP_INT_MAX
    ) {
        unset(
            $__custosRangeRankCount,
            $__custosRangeRankQueryCount,
            $__custosRangeRankRows,
            $__custosRangeRankPosition,
            $__custosRangeRankKey,
            $__custosRangeRankValue,
            $__custosRangeRankQueries,
            $__custosRangeRankOrdinal,
            $__custosRangeRankQuery,
            $__custosRangeRankStart,
            $__custosRangeRankLength,
            $__custosRangeRankCompare,
            $__custosRangeRankA,
            $__custosRangeRankB,
            $__custosRangeRankTree,
            $__custosRangeRankResult,
            $__custosRangeRankPrefix,
            $__custosRangeRankItems,
            $__custosRangeRankIndex,
            $__custosRangeRankSum,
            $__custosRangeRankAt,
            $__custosRangeRankStep
        );
        $out = [];
        foreach ($queries as $query) {
            $count = 0;
            foreach (array_slice($values, $query[0], $query[1]) as $value) {
                if ($value < $query[2]) {
                    ++$count;
                }
            }
            $out[] = $count;
        }

        return $out;
    }
    $__custosRangeRankRows = array();
    $__custosRangeRankPosition = 0;
    foreach ($values as $__custosRangeRankKey => $__custosRangeRankValue) {
        if (
            !\is_int($__custosRangeRankValue)
            || \ReflectionReference::fromArrayElement($values, $__custosRangeRankKey) !== null
        ) {
            unset(
                $__custosRangeRankCount,
                $__custosRangeRankQueryCount,
                $__custosRangeRankRows,
                $__custosRangeRankPosition,
                $__custosRangeRankKey,
                $__custosRangeRankValue,
                $__custosRangeRankQueries,
                $__custosRangeRankOrdinal,
                $__custosRangeRankQuery,
                $__custosRangeRankStart,
                $__custosRangeRankLength,
                $__custosRangeRankCompare,
                $__custosRangeRankA,
                $__custosRangeRankB,
                $__custosRangeRankTree,
                $__custosRangeRankResult,
                $__custosRangeRankPrefix,
                $__custosRangeRankItems,
                $__custosRangeRankIndex,
                $__custosRangeRankSum,
                $__custosRangeRankAt,
                $__custosRangeRankStep
            );
            $out = [];
            foreach ($queries as $query) {
                $count = 0;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value < $query[2]) {
                        ++$count;
                    }
                }
                $out[] = $count;
            }

            return $out;
        }
        $__custosRangeRankRows[] = array($__custosRangeRankValue, $__custosRangeRankPosition);
        $__custosRangeRankPosition++;
    }
    $__custosRangeRankQueries = array();
    $__custosRangeRankOrdinal = 0;
    foreach ($queries as $__custosRangeRankKey => $__custosRangeRankQuery) {
        if (
            !\is_array($__custosRangeRankQuery)
            || \count($__custosRangeRankQuery) !== 3
            || !\array_key_exists(0, $__custosRangeRankQuery)
            || !\array_key_exists(1, $__custosRangeRankQuery)
            || !\array_key_exists(2, $__custosRangeRankQuery)
            || !\is_int($__custosRangeRankQuery[0])
            || !\is_int($__custosRangeRankQuery[1])
            || !\is_int($__custosRangeRankQuery[2])
            || $__custosRangeRankQuery[0] < 0
            || $__custosRangeRankQuery[1] < 0
            || \ReflectionReference::fromArrayElement($queries, $__custosRangeRankKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeRankQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeRankQuery, 1) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeRankQuery, 2) !== null
        ) {
            unset(
                $__custosRangeRankCount,
                $__custosRangeRankQueryCount,
                $__custosRangeRankRows,
                $__custosRangeRankPosition,
                $__custosRangeRankKey,
                $__custosRangeRankValue,
                $__custosRangeRankQueries,
                $__custosRangeRankOrdinal,
                $__custosRangeRankQuery,
                $__custosRangeRankStart,
                $__custosRangeRankLength,
                $__custosRangeRankCompare,
                $__custosRangeRankA,
                $__custosRangeRankB,
                $__custosRangeRankTree,
                $__custosRangeRankResult,
                $__custosRangeRankPrefix,
                $__custosRangeRankItems,
                $__custosRangeRankIndex,
                $__custosRangeRankSum,
                $__custosRangeRankAt,
                $__custosRangeRankStep
            );
            $out = [];
            foreach ($queries as $query) {
                $count = 0;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value < $query[2]) {
                        ++$count;
                    }
                }
                $out[] = $count;
            }

            return $out;
        }
        $__custosRangeRankStart = $__custosRangeRankQuery[0];
        if ($__custosRangeRankStart > $__custosRangeRankCount) {
            $__custosRangeRankStart = $__custosRangeRankCount;
        }
        $__custosRangeRankLength = $__custosRangeRankQuery[1];
        if ($__custosRangeRankLength > $__custosRangeRankCount - $__custosRangeRankStart) {
            $__custosRangeRankLength = $__custosRangeRankCount - $__custosRangeRankStart;
        }
        $__custosRangeRankQueries[] = array(
            $__custosRangeRankQuery[2],
            $__custosRangeRankStart,
            $__custosRangeRankStart + $__custosRangeRankLength,
            $__custosRangeRankOrdinal
        );
        $__custosRangeRankOrdinal++;
    }
    $__custosRangeRankCompare = static function (
        array $__custosRangeRankA,
        array $__custosRangeRankB
    ) { return $__custosRangeRankA[0] <=> $__custosRangeRankB[0]; };
    \usort($__custosRangeRankRows, $__custosRangeRankCompare);
    \usort($__custosRangeRankQueries, $__custosRangeRankCompare);
    $__custosRangeRankTree = \array_fill(0, $__custosRangeRankCount + 1, 0);
    $__custosRangeRankResult = \array_fill(0, $__custosRangeRankQueryCount, 0);
    $__custosRangeRankPrefix = static function (array $__custosRangeRankItems, int $__custosRangeRankIndex) {
        $__custosRangeRankSum = 0;
        while ($__custosRangeRankIndex > 0) {
            $__custosRangeRankSum += $__custosRangeRankItems[$__custosRangeRankIndex];
            $__custosRangeRankIndex -= $__custosRangeRankIndex & (-$__custosRangeRankIndex);
        }

        return $__custosRangeRankSum;
    };
    $__custosRangeRankAt = 0;
    foreach ($__custosRangeRankQueries as $__custosRangeRankQuery) {
        while (
            $__custosRangeRankAt < $__custosRangeRankCount
            && $__custosRangeRankRows[$__custosRangeRankAt][0] < $__custosRangeRankQuery[0]
        ) {
            $__custosRangeRankIndex = $__custosRangeRankRows[$__custosRangeRankAt][1] + 1;
            while ($__custosRangeRankIndex <= $__custosRangeRankCount) {
                $__custosRangeRankTree[$__custosRangeRankIndex]++;
                $__custosRangeRankStep = $__custosRangeRankIndex & (-$__custosRangeRankIndex);
                if ($__custosRangeRankStep > $__custosRangeRankCount - $__custosRangeRankIndex) {
                    break;
                }
                $__custosRangeRankIndex += $__custosRangeRankStep;
            }
            $__custosRangeRankAt++;
        }
        $__custosRangeRankResult[$__custosRangeRankQuery[3]] = $__custosRangeRankPrefix(
            $__custosRangeRankTree,
            $__custosRangeRankQuery[2]
        ) - $__custosRangeRankPrefix($__custosRangeRankTree, $__custosRangeRankQuery[1]);
    }

    return $__custosRangeRankResult;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
