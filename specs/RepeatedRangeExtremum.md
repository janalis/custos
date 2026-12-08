---
id: RepeatedRangeExtremum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeExtremum

## Summary

Index repeated range minima or maxima instead of copying and scanning every slice. An iterative range tree can replace worst-case O(n*q) repeated work with O(n+q log n) time and O(n) auxiliary space, excluding output.

## Detection

The complete function has an ordinary values-array parameter followed by an ordinary queries-array parameter, with no references, defaults or variadics. Its only statements initialize a separate result array to empty, traverse queries by value with a plain query variable and no key binding, and return the result.

The loop's only statement appends the global minimum or maximum of a global array slice. That slice has exactly three positional arguments: the values array, the query's integer index zero and the query's integer index one. Calls have no names, reference arguments or unpacking. Values, queries, query and result variables are distinct, are not superglobals or the reserved this variable, and use ordinary square-bracket offsets. The function does not return by reference.

## Exceptions (no report)

Other bodies, changed inputs, reference iteration, different indexes, slice flags, named arguments, unresolved or shadowed builtins and aliased variable roles are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire foreach loop.
- Severity: warning.
- Message: `Index repeated range extrema: O(n*q) slicing and scanning can become O(n+q log n) time with O(n) auxiliary space.`

Here n is the values-array cardinality and q is the query count. Integer comparisons have constant modeled cost. Short ranges can retain direct scan cost rather than always paying for a logarithmic tree traversal.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. Use the original algorithm for fewer than two values or fewer queries than values. Otherwise require integer values without referenced cells, checking references with the builtin reflection facility, and guard the doubled input cardinality against integer overflow before allocating an iterative tree with twice as many slots as values.

Store input values as insertion-ordered leaves and compute each parent minimum or maximum from its children. Each query must be an ordinary array containing exactly indexes zero and one, holding a nonnegative integer offset and a strictly positive integer length. Neither endpoint nor the outer query element may be referenced. Clamp the offset to the input cardinality and clamp the length to the remaining cardinality before forming any endpoint sum. Empty clamped ranges execute the original algorithm so its empty-slice errors remain unchanged.

Scan the tree's leaf values directly when the clamped range length is at most the tree's maximum node depth. Otherwise use an iterative logarithmic range query. Preserve arbitrary input keys, query iteration order, duplicate extrema, negative and extreme integers and oversized lengths. Tree storage depends only on the actual input cardinality, never on an untrusted requested endpoint.

Malformed queries, negative endpoints, unsupported values, referenced cells, oversized tree indexes and empty ranges run the original body after releasing all generated temporary values. Preserve original errors, warnings, coercions, negative slicing behavior and object destruction order. Generated locals do not collide with the original function. Additional memory and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function minima(array $values, array $queries)
{
    $result = [];
    <warning descr="Index repeated range extrema: O(n*q) slicing and scanning can become O(n+q log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $result[] = min(array_slice($values, $query[0], $query[1]));
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
