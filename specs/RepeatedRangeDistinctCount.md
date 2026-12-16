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

A function with two ordinary array parameters initializes an empty output list, iterates over queries, appends count of array_unique of array_slice of the values using query fields zero and one as offset and length, and returns the output. The value array, queries, query variable and result are distinct ordinary variables. Iteration has no key or reference binding and contains no additional work. Builtin calls use ordinary positional arguments, with the default uniqueness comparison. Exclude default, reference and variadic parameters and superglobals. Strict-types declarations are allowed.

## Exceptions (no report)

- E1. Exclude explicit uniqueness flags, computed query fields, custom functions, named or unpacked arguments, keyed output, references, extra work and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Index latest occurrences: repeated slice deduplication can become expected O((n+q)*log(n)) time with O(n+q) auxiliary space; retain query order and empty-range zeros.`

The dimensions n and q count values and queries. Integer hash access uses expected unit-cost indexing. The cost comparison describes worst-case workloads: many short or empty queries can favor the original scan.

## Fix

None. Answer the queries offline in order of their end position: sweep the values once, keep a Fenwick tree that marks only the latest position of each value seen so far, and read each query's count as a prefix-sum difference over its clipped range, for expected O((n+q) log n) time and O(n+q) extra memory. This only matches the original for integer values and well-formed integer offset and length pairs without reference elements. Validating that at runtime, restoring the original query order and keeping the original loop as a fallback would add more code than it removes, so the rewrite is left to the developer.

## Options

None.

## PHP versions

No gating.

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

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
