---
id: RepeatedRangeBitwiseXor
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeBitwiseXor

## Summary

Answer repeated slice bitwise-XOR queries through indexed prefix XOR values. Repeated scanning can become O(n + q) time with O(n) auxiliary space, excluding output.

## Detection

An exact function, method or closure with two ordinary array parameters initializes an empty output list. For each query initialize a mask to integer zero, iterate the global array_slice(values, query[0], query[1]) result, apply mask ^= value, append the mask, and finally return the output list. Require positional arguments, distinct ordinary local roles, unkeyed by-value loops and no additional effects. Exclude reference callables, parameters or captures, defaults, variadics, superglobals, and captured algorithm-role locals.

The query slice may be assigned to a distinct local immediately before the mask initializer, or immediately after it. The inner traversal must consume only that local, with no other use or capture.

## Exceptions (no report)

Exclude altered operators, operands, bounds, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range bitwise XOR: repeated slice scans can become O(n + q) time with O(n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

From PHP 8.0 offer a risky guarded whole-callable rewrite. Require at least two values and at least as many queries as values. Fully validate all value cells as nonreferenced native integers, including negative values, and all query cells as nonreferenced exact two-element arrays with keys 0 and 1 containing nonreferenced nonnegative native integers. Otherwise run the original body after temporary cleanup.

Build prefix XOR values in input iteration order, starting with integer zero. Answer each nonempty query by XORing the two bounding prefix values. Clamp length against the remaining input before adding offsets. Zero length and out-of-range offsets yield zero. Check prefix-table size and index arithmetic before indexed processing; unsupported sizes retain the original implementation. Preserve query order, sequential output keys and input pointer state. Negative offsets or lengths and unsupported values preserve native coercions, warnings, errors and side effects through fallback.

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
    <warning descr="Index range bitwise XOR: repeated slice scans can become O(n + q) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $mask = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            $mask ^= $value;
        }
        $out[] = $mask;
    }</warning>

    return $out;
}
```

## Divergences

Native rule; no upstream counterpart.
