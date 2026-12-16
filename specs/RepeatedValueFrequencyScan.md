---
id: RepeatedValueFrequencyScan
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# RepeatedValueFrequencyScan

## Summary

Index strict frequencies once: O(n*q) repeated counting can become expected O(n+q) time with O(n) auxiliary space.

## Detection

Two ordinary array parameters contain values and queries. Initialize an empty output list. For each query initialize a count to zero, scan values and increment count on strict identity, then append count. Return the output list, preserving query order and repetitions. Require exact whole-function bodies, distinct ordinary locals, by-value loops without key bindings, ordinary array parameters without defaults or references, and no alternative branches or extra work. Exclude comments, superglobals, ticks declarations, and files containing line-number magic constants. Strict-types declarations are allowed. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

- E1. Exclude loose comparisons, keyed outputs, altered update or break behavior, reference bindings, extra statements and other unrecognized shapes.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index strict frequencies once: O(n*q) repeated counting can become expected O(n+q) time with O(n) auxiliary space.`

## Fix

None. When the values and queries are integers or strings, a hand-written version can count each value once in a hash map, keeping integers and numeric strings apart (for example by prefixing the key with its type), then look up each query and append its count or zero. That takes expected O(n+q) time with O(n) extra memory instead of O(n*q). It is left to the developer because a safe automatic rewrite, which must validate every element and keep the original loops for other values, would add more code than it removes.

## Options

None.

## PHP versions

No version restriction.

## Examples

```php
<?php

function ranks(array $values, array $queries)
{
    $result = [];
    <warning descr="Index strict frequencies once: O(n*q) repeated counting can become expected O(n+q) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $rank = 0;
        foreach ($values as $value) {
            if ($value === $query) {
                ++$rank;
            }
        }
        $result[] = $rank;
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
