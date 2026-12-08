---
id: RepeatedRangeBitwiseOr
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeBitwiseOr

## Summary

Answer repeated slice bitwise-OR queries through an indexed sparse table. Repeated scanning can become O(n log n + q) time with O(n log n) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a mask to integer zero, iterate the global array_slice(values, query[0], query[1]) result, apply mask |= value, append the mask, and finally return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters or captures, defaults, variadics, superglobals, and captured algorithm-role locals.

The slice may instead be assigned to a distinct ordinary local immediately before its traversal. The mask initialization and slice assignment may appear in either adjacent order. The local has no other use and cannot be captured or share another algorithm role. The exact-body, ordinary-assignment and reference exclusions remain in force.

## Exceptions (no report)

Exclude altered operators, operands, bounds, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range bitwise OR: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Fully validate all value cells as nonreferenced, nonnegative native integers and all query cells as nonreferenced exact two-element arrays with keys 0 and 1 containing nonreferenced nonnegative native integers. Otherwise run the original body after temporary cleanup.

Normalize values in iteration order and construct powers-of-two interval OR values and integer floor logarithms. Answer each nonempty query with two possibly overlapping indexed blocks. Clamp length against the remaining input before adding offsets. Zero length and out-of-range offsets yield zero. Check table-size, doubling and index arithmetic before indexed processing; unsupported sizes retain the original implementation. Preserve query order, sequential output keys and input pointer state. Negative offsets or lengths and unsupported values preserve native coercions, warnings, errors and side effects through fallback.

Reject fixes around comments, ticks and line-number magic constants. Generated locals are fresh. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function rangeMasks(array $values, array $queries)
{
    $out = [];
    <warning descr="Index range bitwise OR: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space.">foreach ($queries as $query) {
        $mask = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            $mask |= $value;
        }
        $out[] = $mask;
    }</warning>

    return $out;
}
```

## Divergences

Native rule; no upstream counterpart.
