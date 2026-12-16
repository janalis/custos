---
id: QuadraticEqualPairCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# QuadraticEqualPairCount

## Summary

Count prior occurrences instead of comparing every pair: O(n²) strict equal-pair counting becomes expected O(n) time with O(n) auxiliary space.

## Detection

A function with one ordinary array parameter initializes an integer total to zero, saves count of the input to a local variable, traverses indices i from zero and j from i+1 while both are below the saved count, increments total when the two indexed values are strictly identical (the i value and the j value may be written in either order), and returns total. Both loops increment their own index by one, each body contains only the recognized statement, and the comparison has no alternative branch. Input, total, count and indices are distinct ordinary variables. The count call resolves to the builtin with one ordinary positional argument. Exclude default, variadic or reference parameters, comments, ticks and superglobals. Strict-types declarations are allowed.

## Exceptions (no report)

- E1. Exclude loose equality, different pair boundaries, self-comparisons, reference operations, additional statements and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Count prior occurrences: O(n²) strict pair comparisons become expected O(n) time with O(n) auxiliary space; count each unordered equal pair once.`

The dimension n counts input entries. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

None. A single pass can keep a hash map from each value to how often it has appeared so far, adding that prior count to the total before incrementing it; this runs in expected linear time with linear extra memory. It holds for lists of integers or strings, which need a type tag in the key to keep integer and numeric-string values apart, and an overflow check if the total may exceed the integer range. The rewrite is left to the developer because a safe automatic one, with its input validation and fallback, would add more code than it removes.

## Options

None.

## PHP versions

Reporting has no version restriction.

## Examples

```php
<?php

function equalPairs(array $values)
{
    $total = 0;
    $n = count($values);
    <warning descr="Count prior occurrences: O(n²) strict pair comparisons become expected O(n) time with O(n) auxiliary space; count each unordered equal pair once.">for ($i = 0; $i < $n; ++$i) {
        for ($j = $i + 1; $j < $n; ++$j) {
            if ($values[$i] === $values[$j]) {
                ++$total;
            }
        }
    }</warning>

    return $total;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
