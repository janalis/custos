---
id: NestedEqualPairCount
group: Complexity
kind: syntax
needs: []
php: { min: "", max: "" }
---

# NestedEqualPairCount

## Summary

Count right-side frequencies instead of comparing the full Cartesian product: O(n*m) strict equal-pair counting becomes expected O(n+m) time with O(m) auxiliary space.

## Detection

A function with two ordinary array parameters initializes an integer total to zero, iterates over left values and then right values, increments total when the values are strictly identical, and returns total. Both loops use distinct ordinary variables without key or reference binding. Each body contains only the recognized statement, and the comparison has no alternative branch. Collections, iteration variables and total are distinct. Exclude default, reference and variadic parameters, comments, ticks and superglobals. Strict-types declarations are allowed. The identity test is recognized with its two values written in either order.

## Exceptions (no report)

- E1. Exclude loose equality, different accumulation, reference iteration, extra work and unrecognized algorithms.
- E2. This rule counts the entire Cartesian product, including all duplicate multiplicities.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Count right-side frequencies: O(n*m) strict comparisons become expected O(n+m) time with O(m) auxiliary space; retain full Cartesian duplicate multiplicities.`

The dimensions n and m count left and right entries. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

None.

When both arrays hold only integer and string values with no referenced elements, counting how often each right-side value occurs (keyed by type and value, so integers and numeric strings stay distinct) and then summing those counts over the left side gives the same total in expected linear time, at the cost of a frequency table. Other value types, references, and totals that would overflow the integer range still need the nested loops. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function matchingPairs(array $left, array $right)
{
    $total = 0;
    <warning descr="Count right-side frequencies: O(n*m) strict comparisons become expected O(n+m) time with O(m) auxiliary space; retain full Cartesian duplicate multiplicities.">foreach ($left as $a) {
        foreach ($right as $b) {
            if ($a === $b) {
                ++$total;
            }
        }
    }</warning>

    return $total;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
