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

- E1. Exclude altered operators, operands, bounds, initializers, keyed output, additional statements and user-defined slice functions.

## Report

- Range: the outer query loop.
- Severity: warning.
- Message: `Index range bitwise XOR: repeated slice scans can become O(n + q) time with O(n) auxiliary space.`

The bounds describe repeated work; they do not promise a universal speedup.

## Fix

None. A faster version can be written by hand: build a prefix table where each entry is the XOR of all earlier values, then answer each query by XORing the two prefix entries that bound its clamped range. This takes O(n + q) time with O(n) extra memory, but it only matches the original for integer values and queries holding non-negative integer offsets and lengths, without references. Guarding every other input automatically would add more code than the loops it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no PHP-version restriction.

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

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
