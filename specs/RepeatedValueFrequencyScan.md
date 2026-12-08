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

Two ordinary array parameters contain values and queries. Initialize an empty output list. For each query initialize a count to zero, scan values and increment count on strict identity, then append count. Return the output list, preserving query order and repetitions. Require exact whole-function bodies, distinct ordinary locals, by-value loops without key bindings, ordinary array parameters without defaults or references, and no alternative branches or extra work. Exclude comments, superglobals, ticks declarations, and files containing line-number magic constants. Strict-types declarations are allowed. Source-line changes could otherwise alter observed results in an unrelated function. The strict identity comparison is matched with its operands in either order.

## Exceptions (no report)

Exclude loose comparisons, keyed outputs, altered update or break behavior, reference bindings, extra statements and other unrecognized shapes.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index strict frequencies once: O(n*q) repeated counting can become expected O(n+q) time with O(n) auxiliary space.`

## Fix

On PHP 8.0 and later offer a risky guarded whole-function optimization. Validate both arrays fully as nonreferenced integer or string cells. Build type-distinguishing frequency buckets for values, then append each query frequency or zero when absent. Preserve strict integer/string distinction, duplicates, sparse input keys and sequential output keys. Unsupported values and references execute the original algorithm after temporary cleanup. Extra memory and eager validation require risky-fix opt-in. Return behavior and native equality semantics remain unchanged.

Expected hash access assumes ordinary average-case table behavior. Encoding and hashing string values cost time proportional to their byte lengths. The estimates count elements and queries rather than string bytes.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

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

Native rule; no upstream counterpart.
