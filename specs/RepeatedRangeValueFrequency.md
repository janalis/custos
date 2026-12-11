---
id: RepeatedRangeValueFrequency
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeValueFrequency

## Summary

Index value positions once instead of slicing and counting each queried range. Repeated O(q*w) copying and strict comparisons can become expected O(n+q log n) time with O(n) auxiliary space, excluding output.

## Detection

A function, method or closure with two ordinary array parameters initializes an empty output list. For every query it initializes an integer counter to zero, iterates over global array_slice(values, query[0], query[1]), increments the counter when the value is strictly identical to query[2], appends the counter and returns the output. Also accept a separate slice assignment adjacent to the counter initialization in either order, followed by iteration over that distinct slice variable. There is no intervening work, other use or capture of the materialized slice. Require exact bodies, distinct ordinary locals, positional resolved builtin arguments, square-bracket query indexes and by-value loops without key binding. Exclude reference callables, defaults, variadics, reference parameters, any reference captures, captured algorithm-role locals and superglobals. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

Exclude loose equality, reversed operands, different tuple indexes, additional slice arguments, keyed output, altered increments, extra effects and other unrecognized shapes.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range value positions: repeated slicing and counting can become expected O(n+q log n) time with O(n) auxiliary space.`

n is input cardinality, q is query count and w is slice cardinality. Expected hash access assumes ordinary average-case table behavior. Encoding and hashing strings cost time proportional to their byte lengths. The complexity estimate models element counts rather than string bytes and does not promise every workload is faster.

## Fix

On PHP 8.0 or later offer a risky guarded whole-callable rewrite. Require at least two input values and at least as many queries as values. Fully validate input cells as nonreferenced integers or strings and queries as exact nonreferenced three-element arrays with nonnegative integer offset and length and a nonreferenced integer or string needle.

Normalize input positions to insertion order. Store each value's ascending positions in a type-distinguishing bucket, preserving strict integer/string identity. For each query, clamp the length by remaining input cardinality before adding the offset. Empty or out-of-range slices produce zero. Subtract lower-bound positions at the range start and exclusive end. Preserve duplicate multiplicities, input key independence, query order and duplicate queries, and sequential result keys.

Negative or unsupported query fields, referenced cells and other unsupported inputs execute the original algorithm after generated temporary cleanup, preserving coercions, warnings, errors and side effects. Reject comments, ticks and files with line-number magic constants. Use fresh private locals and safe bounded position arithmetic. Additional memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no explicit gating. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function rangeCounts(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range value positions: repeated slicing and counting can become expected O(n+q log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            if ($value === $query[2]) {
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

function rangeCounts(array $values, array $queries)
{
    $__custosRangeFrequencyCount = \count($values);
    if (
        $__custosRangeFrequencyCount < 2
        || $__custosRangeFrequencyCount === \PHP_INT_MAX
        || \count($queries) < $__custosRangeFrequencyCount
    ) {
        unset(
            $__custosRangeFrequencyCount,
            $__custosRangeFrequencyKey,
            $__custosRangeFrequencyValue,
            $__custosRangeFrequencyBuckets,
            $__custosRangeFrequencyPosition,
            $__custosRangeFrequencyHash,
            $__custosRangeFrequencyQuery,
            $__custosRangeFrequencyOffset,
            $__custosRangeFrequencyLength,
            $__custosRangeFrequencyEnd,
            $__custosRangeFrequencyLower,
            $__custosRangeFrequencyItems,
            $__custosRangeFrequencyNeedle,
            $__custosRangeFrequencyLeft,
            $__custosRangeFrequencyRight,
            $__custosRangeFrequencyMiddle,
            $__custosRangeFrequencyResult
        );
        $out = [];
        foreach ($queries as $query) {
            $count = 0;
            foreach (array_slice($values, $query[0], $query[1]) as $value) {
                if ($value === $query[2]) {
                    ++$count;
                }
            }
            $out[] = $count;
        }

        return $out;
    }
    foreach ($values as $__custosRangeFrequencyKey => $__custosRangeFrequencyValue) {
        if (
            (!\is_int($__custosRangeFrequencyValue) && !\is_string($__custosRangeFrequencyValue))
            || \ReflectionReference::fromArrayElement($values, $__custosRangeFrequencyKey) !== null
        ) {
            unset(
                $__custosRangeFrequencyCount,
                $__custosRangeFrequencyKey,
                $__custosRangeFrequencyValue,
                $__custosRangeFrequencyBuckets,
                $__custosRangeFrequencyPosition,
                $__custosRangeFrequencyHash,
                $__custosRangeFrequencyQuery,
                $__custosRangeFrequencyOffset,
                $__custosRangeFrequencyLength,
                $__custosRangeFrequencyEnd,
                $__custosRangeFrequencyLower,
                $__custosRangeFrequencyItems,
                $__custosRangeFrequencyNeedle,
                $__custosRangeFrequencyLeft,
                $__custosRangeFrequencyRight,
                $__custosRangeFrequencyMiddle,
                $__custosRangeFrequencyResult
            );
            $out = [];
            foreach ($queries as $query) {
                $count = 0;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value === $query[2]) {
                        ++$count;
                    }
                }
                $out[] = $count;
            }

            return $out;
        }
    }
    foreach ($queries as $__custosRangeFrequencyKey => $__custosRangeFrequencyQuery) {
        if (
            !\is_array($__custosRangeFrequencyQuery)
            || \count($__custosRangeFrequencyQuery) !== 3
            || !\array_key_exists(0, $__custosRangeFrequencyQuery)
            || !\array_key_exists(1, $__custosRangeFrequencyQuery)
            || !\array_key_exists(2, $__custosRangeFrequencyQuery)
            || !\is_int($__custosRangeFrequencyQuery[0])
            || !\is_int($__custosRangeFrequencyQuery[1])
            || $__custosRangeFrequencyQuery[0] < 0
            || $__custosRangeFrequencyQuery[1] < 0
            || (!\is_int($__custosRangeFrequencyQuery[2]) && !\is_string($__custosRangeFrequencyQuery[2]))
            || \ReflectionReference::fromArrayElement($queries, $__custosRangeFrequencyKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeFrequencyQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeFrequencyQuery, 1) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeFrequencyQuery, 2) !== null
        ) {
            unset(
                $__custosRangeFrequencyCount,
                $__custosRangeFrequencyKey,
                $__custosRangeFrequencyValue,
                $__custosRangeFrequencyBuckets,
                $__custosRangeFrequencyPosition,
                $__custosRangeFrequencyHash,
                $__custosRangeFrequencyQuery,
                $__custosRangeFrequencyOffset,
                $__custosRangeFrequencyLength,
                $__custosRangeFrequencyEnd,
                $__custosRangeFrequencyLower,
                $__custosRangeFrequencyItems,
                $__custosRangeFrequencyNeedle,
                $__custosRangeFrequencyLeft,
                $__custosRangeFrequencyRight,
                $__custosRangeFrequencyMiddle,
                $__custosRangeFrequencyResult
            );
            $out = [];
            foreach ($queries as $query) {
                $count = 0;
                foreach (array_slice($values, $query[0], $query[1]) as $value) {
                    if ($value === $query[2]) {
                        ++$count;
                    }
                }
                $out[] = $count;
            }

            return $out;
        }
    }
    $__custosRangeFrequencyBuckets = array();
    $__custosRangeFrequencyPosition = 0;
    foreach ($values as $__custosRangeFrequencyValue) {
        $__custosRangeFrequencyHash = (\is_int(
            $__custosRangeFrequencyValue
        ) ? 'i:' : 's:').$__custosRangeFrequencyValue;
        $__custosRangeFrequencyBuckets[$__custosRangeFrequencyHash][] = $__custosRangeFrequencyPosition;
        $__custosRangeFrequencyPosition++;
    }
    $__custosRangeFrequencyLower = static function (
        array $__custosRangeFrequencyItems,
        int $__custosRangeFrequencyNeedle
    ) {
        $__custosRangeFrequencyLeft = 0;
        $__custosRangeFrequencyRight = \count($__custosRangeFrequencyItems);
        while ($__custosRangeFrequencyLeft < $__custosRangeFrequencyRight) {
            $__custosRangeFrequencyMiddle = $__custosRangeFrequencyLeft + \intdiv(
                $__custosRangeFrequencyRight - $__custosRangeFrequencyLeft,
                2
            );
            if ($__custosRangeFrequencyItems[$__custosRangeFrequencyMiddle] < $__custosRangeFrequencyNeedle) {
                $__custosRangeFrequencyLeft = $__custosRangeFrequencyMiddle + 1;
            } else {
                $__custosRangeFrequencyRight = $__custosRangeFrequencyMiddle;
            }
        }

        return $__custosRangeFrequencyLeft;
    };
    $__custosRangeFrequencyResult = array();
    foreach ($queries as $__custosRangeFrequencyQuery) {
        $__custosRangeFrequencyOffset = $__custosRangeFrequencyQuery[0];
        $__custosRangeFrequencyLength = $__custosRangeFrequencyQuery[1];
        if ($__custosRangeFrequencyOffset >= $__custosRangeFrequencyCount || $__custosRangeFrequencyLength === 0) {
            $__custosRangeFrequencyResult[] = 0;
            continue;
        }
        if ($__custosRangeFrequencyLength > $__custosRangeFrequencyCount - $__custosRangeFrequencyOffset) {
            $__custosRangeFrequencyLength = $__custosRangeFrequencyCount - $__custosRangeFrequencyOffset;
        }
        $__custosRangeFrequencyEnd = $__custosRangeFrequencyOffset + $__custosRangeFrequencyLength;
        $__custosRangeFrequencyHash = (\is_int(
            $__custosRangeFrequencyQuery[2]
        ) ? 'i:' : 's:').$__custosRangeFrequencyQuery[2];
        if (!isset($__custosRangeFrequencyBuckets[$__custosRangeFrequencyHash])) {
            $__custosRangeFrequencyResult[] = 0;
            continue;
        }
        $__custosRangeFrequencyResult[] = $__custosRangeFrequencyLower(
            $__custosRangeFrequencyBuckets[$__custosRangeFrequencyHash],
            $__custosRangeFrequencyEnd
        ) - $__custosRangeFrequencyLower(
            $__custosRangeFrequencyBuckets[$__custosRangeFrequencyHash],
            $__custosRangeFrequencyOffset
        );
    }

    return $__custosRangeFrequencyResult;
}
```

## Divergences

Native rule; no upstream counterpart.
