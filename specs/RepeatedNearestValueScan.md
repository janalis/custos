---
id: RepeatedNearestValueScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedNearestValueScan

## Summary

Sort integer candidates once and inspect the neighboring values for each query. O(n*q) repeated scans can become O((n+q) log n) time with O(n) auxiliary space, excluding output.

## Detection

A complete function, method, or block closure has ordinary values-array and queries-array parameters. Its three statements initialize an empty result array, traverse queries by value without a key binding, and return the result.

Each query initializes a distinct best value to null and a distinct distance to the resolved global PHP_INT_MAX constant. A by-value value loop then assigns the resolved global abs of value minus query or query minus value to a distinct candidate-distance local. Its only other statement tests candidate distance strictly less than best distance and, in that order, assigns best distance from candidate distance and best value from the current value. Append the best value to the result after the value loop.

Alternatively, the value loop consists only of the update condition, with the same resolved absolute difference written directly on the left of the strict comparison and again in the distance assignment. No candidate-distance temporary is present in that form. Both calls must use the same subtraction direction, either value minus query or query minus value, without added work.

All algorithm variable roles are distinct ordinary cells (eight in the temporary form, seven in the inline form). Exclude references, default or variadic parameters, reference returns, superglobals, the reserved this variable, key bindings, alternative branches, added effects, and altered comparison or assignment order. Closure captures cannot refer to algorithm roles or use references. Calls use one ordinary positional argument without unpacking or reference syntax.

## Exceptions (no report)

- E1. Other shapes, custom absolute-value functions, shadowed initial constants, nonstrict updates, mixed subtraction directions between repeated calls, extra work, or different returned values are excluded.
- E2. A complexity estimate alone does not establish an opportunity.

## Report

- Range: the complete query loop.
- Severity: warning.
- Message: `Sort nearest-value candidates once: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.`

Here n counts values and q counts queries. The modeled fast path uses constant-cost integer comparisons.

## Fix

None. A faster version can be written by hand: sort the values once together with their original positions, then for each query binary-search the first value not below it and compare that value with its predecessor, breaking ties by the earlier original position. This takes O((n+q)*log(n)) time with O(n) extra memory, but it only matches the original for integer values and queries small enough that their differences cannot overflow, without references. Guarding those inputs automatically would add more code than the loops it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Diagnostics have no restriction.

## Examples

```php
<?php

function nearest_values(array $values, array $queries)
{
    $out = [];
    <warning descr="Sort nearest-value candidates once: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $best = null;
        $distance = PHP_INT_MAX;
        foreach ($values as $value) {
            $candidate = abs($value - $query);
            if ($candidate < $distance) {
                $distance = $candidate;
                $best = $value;
            }
        }
        $out[] = $best;
    }</warning>

    return $out;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
