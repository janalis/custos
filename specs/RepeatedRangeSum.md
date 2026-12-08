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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
