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

## Divergences

Native rule; no upstream counterpart.
