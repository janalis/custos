---
id: RepeatedRangeDistinctCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeDistinctCount

## Summary

Index latest occurrences instead of repeatedly slicing and deduplicating: repeated range distinct counts can become expected O((n+q)*log(n)) time with O(n+q) auxiliary space.

## Detection

A function with two ordinary array parameters initializes an empty output list, iterates over queries, appends count of array_unique of array_slice of the values using query fields zero and one as offset and length, and returns the output. The value array, queries, query variable and result are distinct ordinary variables. Iteration has no key or reference binding and contains no additional work. Builtin calls use ordinary positional arguments, with the default uniqueness comparison. Exclude default, reference and variadic parameters and superglobals. Comments and ticks exclude the quick-fix. Strict-types declarations are allowed.

## Exceptions (no report)

Exclude explicit uniqueness flags, computed query fields, custom functions, named or unpacked arguments, keyed output, references, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index latest occurrences: repeated slice deduplication can become expected O((n+q)*log(n)) time with O(n+q) auxiliary space; retain query order and empty-range zeros.`

The dimensions n and q count values and queries. Integer hash access uses expected unit-cost indexing.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite for nonreferenced integer values and nonreferenced two-element query arrays containing nonnegative integer offset and length at keys zero and one. Use the indexed path only with at least two values and at least as many queries as values; otherwise execute the original body. Clamp offsets and lengths to the input cardinality before adding them. Empty or out-of-range intervals produce zero. Answer queries in end-position order using latest-occurrence prefix counts, then restore original query order and sequential output keys with the pointer at the first element. Preserve duplicate query results, array iteration order and the default uniqueness semantics for integer values. Check allocation and prefix-index arithmetic against platform integer bounds. Release all generated temporaries before executing the original body for unsupported types, query shapes, references or size limits. Eager validation and extra memory require risky-fix opt-in.

The cost comparison describes worst-case workloads. Many short or empty queries can favor the original scan even when the indexed-path size thresholds hold.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

## Examples

```php
<?php

function distinctRanges(array $values, array $queries)
{
    $result = [];
    <warning descr="Index latest occurrences: repeated slice deduplication can become expected O((n+q)*log(n)) time with O(n+q) auxiliary space; retain query order and empty-range zeros.">foreach ($queries as $query) {
        $result[] = count(array_unique(array_slice($values, $query[0], $query[1])));
    }</warning>

    return $result;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
