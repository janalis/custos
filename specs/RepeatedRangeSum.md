---
id: RepeatedRangeSum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedRangeSum

## Summary

Precompute prefix totals instead of repeatedly copying and summing arbitrary ranges. Worst-case O(n*q) repeated slice work can become O(n+q) time with O(n) auxiliary space, excluding output.

## Detection

The complete function has an ordinary values-array parameter followed by an ordinary queries-array parameter, with no references, defaults or variadics. Its only statements initialize a separate result array to empty, traverse queries by value with a plain query variable and no key binding, and return the result.

The loop's only statement appends the global sum of a global array slice. That slice has exactly three positional arguments: the values array, the query's integer index zero and the query's integer index one. Calls have no names, reference arguments or unpacking. Values, queries, query and result variables are distinct, are not superglobals or the reserved this variable, and use ordinary square-bracket offsets. The function does not return by reference.

## Exceptions (no report)

Other bodies, changed inputs, reference iteration, different indexes, slice flags, named arguments, unresolved or shadowed builtins and aliased variable roles are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire foreach loop.
- Severity: warning.
- Message: `Precompute range totals: O(n*q) repeated slicing and summing can become O(n+q) time with O(n) auxiliary space.`

Here n is the values-array cardinality and q is the query count. Integer addition and subtraction have constant modeled cost.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. Empty queries return an empty result immediately. Otherwise build insertion-ordered prefix totals starting with zero. Require nonnegative integer values with no referenced cells, checking references with the builtin reflection facility, and check the remaining integer range before each addition so the complete total fits an integer.

Each query must be an ordinary array containing exactly indexes zero and one, both nonnegative integers and neither a referenced cell. The outer query element must not be referenced either. Clamp the offset to the input cardinality, then clamp the length to the remaining cardinality before calculating the endpoint. Subtract the offset's prefix from the endpoint's prefix and append the difference. This preserves zero lengths, offsets beyond the input, lengths extending past the end, arbitrary input keys, query iteration order and integer endpoints near the platform limit without overflowing offset-plus-length arithmetic.

Malformed queries, negative endpoints, unsupported values, referenced elements and potentially overflowing totals run the original function body unchanged after releasing generated temporary values. Preserve original errors, warnings, coercions, negative slicing behavior and object destruction order. Generated locals cannot collide with the original function. Prefix storage uses O(n) additional memory; additional memory and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function totals(array $values, array $queries)
{
    $result = [];
    <warning descr="Precompute range totals: O(n*q) repeated slicing and summing can become O(n+q) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $result[] = array_sum(array_slice($values, $query[0], $query[1]));
    }</warning>

    return $result;
}
```

```php
<?php

function totals(array $values, array $queries)
{
    if ($queries === array()) {
        return array();
    }
    $__custosRangePrefixes = array(0);
    $__custosRangeTotal = 0;
    foreach ($values as $__custosRangeKey => $__custosRangeValue) {
        if (
            !\is_int($__custosRangeValue)
            || $__custosRangeValue < 0
            || \ReflectionReference::fromArrayElement($values, $__custosRangeKey) !== null
            || $__custosRangeValue > \PHP_INT_MAX - $__custosRangeTotal
        ) {
            unset(
                $__custosRangePrefixes,
                $__custosRangeTotal,
                $__custosRangeValue,
                $__custosRangeKey,
                $__custosRangeCount,
                $__custosRangeQuery,
                $__custosRangeQueryKey,
                $__custosRangeOffset,
                $__custosRangeLength,
                $__custosRangeEnd,
                $__custosRangeResult
            );
            $result = [];
            foreach ($queries as $query) {
                $result[] = array_sum(array_slice($values, $query[0], $query[1]));
            }

            return $result;
        }
        $__custosRangeTotal += $__custosRangeValue;
        $__custosRangePrefixes[] = $__custosRangeTotal;
    }
    $__custosRangeCount = \count($values);
    $__custosRangeResult = array();
    foreach ($queries as $__custosRangeQueryKey => $__custosRangeQuery) {
        if (
            !\is_array($__custosRangeQuery)
            || \count($__custosRangeQuery) !== 2
            || !\array_key_exists(0, $__custosRangeQuery)
            || !\array_key_exists(1, $__custosRangeQuery)
            || !\is_int($__custosRangeQuery[0])
            || !\is_int($__custosRangeQuery[1])
            || $__custosRangeQuery[0] < 0
            || $__custosRangeQuery[1] < 0
            || \ReflectionReference::fromArrayElement($queries, $__custosRangeQueryKey) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeQuery, 0) !== null
            || \ReflectionReference::fromArrayElement($__custosRangeQuery, 1) !== null
        ) {
            unset(
                $__custosRangePrefixes,
                $__custosRangeTotal,
                $__custosRangeValue,
                $__custosRangeKey,
                $__custosRangeCount,
                $__custosRangeQuery,
                $__custosRangeQueryKey,
                $__custosRangeOffset,
                $__custosRangeLength,
                $__custosRangeEnd,
                $__custosRangeResult
            );
            $result = [];
            foreach ($queries as $query) {
                $result[] = array_sum(array_slice($values, $query[0], $query[1]));
            }

            return $result;
        }
        $__custosRangeOffset = $__custosRangeQuery[0];
        if ($__custosRangeOffset > $__custosRangeCount) {
            $__custosRangeOffset = $__custosRangeCount;
        }
        $__custosRangeLength = $__custosRangeQuery[1];
        if ($__custosRangeLength > $__custosRangeCount - $__custosRangeOffset) {
            $__custosRangeLength = $__custosRangeCount - $__custosRangeOffset;
        }
        $__custosRangeEnd = $__custosRangeOffset + $__custosRangeLength;
        $__custosRangeResult[] = $__custosRangePrefixes[$__custosRangeEnd] - $__custosRangePrefixes[$__custosRangeOffset];
    }

    return $__custosRangeResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
