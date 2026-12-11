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

Exclude loose equality, different pair boundaries, self-comparisons, reference operations, additional statements and unrecognized algorithms.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Count prior occurrences: O(n²) strict pair comparisons become expected O(n) time with O(n) auxiliary space; count each unordered equal pair once.`

The dimension n counts input entries. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite accepting only nonreferenced integer or string elements of a list with sequential numeric keys. Type-prefixed hash keys preserve strict integer versus numeric-string identity. For each value, add its previous frequency to the total, then increment the frequency. Check the total against the platform integer maximum before addition; if it would overflow, execute the original body, preserving its integer-to-float behavior. Release every generated temporary before fallback for unsupported types, references, keys or overflow. Extra memory and eager validation require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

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

```php
<?php

function equalPairs(array $values)
{
    $__custosEqualPairsCounts = array();
    $__custosEqualPairsTotal = 0;
    $__custosEqualPairsExpected = 0;
    foreach ($values as $__custosEqualPairsKey => $__custosEqualPairsValue) {
        if (
            $__custosEqualPairsKey !== $__custosEqualPairsExpected
            || (!\is_int($__custosEqualPairsValue) && !\is_string($__custosEqualPairsValue))
            || \ReflectionReference::fromArrayElement($values, $__custosEqualPairsKey) !== null
        ) {
            unset(
                $__custosEqualPairsCounts,
                $__custosEqualPairsKey,
                $__custosEqualPairsValue,
                $__custosEqualPairsExpected,
                $__custosEqualPairsHash,
                $__custosEqualPairsPrior,
                $__custosEqualPairsTotal
            );
            $total = 0;
            $n = count($values);
            for ($i = 0; $i < $n; ++$i) {
                for ($j = $i + 1; $j < $n; ++$j) {
                    if ($values[$i] === $values[$j]) {
                        ++$total;
                    }
                }
            }

            return $total;
        }
        $__custosEqualPairsExpected++;
        $__custosEqualPairsHash = (\is_int($__custosEqualPairsValue) ? 'i:' : 's:').$__custosEqualPairsValue;
        $__custosEqualPairsPrior = isset(
            $__custosEqualPairsCounts[$__custosEqualPairsHash]
        ) ? $__custosEqualPairsCounts[$__custosEqualPairsHash] : 0;
        if ($__custosEqualPairsPrior > \PHP_INT_MAX - $__custosEqualPairsTotal) {
            unset(
                $__custosEqualPairsCounts,
                $__custosEqualPairsKey,
                $__custosEqualPairsValue,
                $__custosEqualPairsExpected,
                $__custosEqualPairsHash,
                $__custosEqualPairsPrior,
                $__custosEqualPairsTotal
            );
            $total = 0;
            $n = count($values);
            for ($i = 0; $i < $n; ++$i) {
                for ($j = $i + 1; $j < $n; ++$j) {
                    if ($values[$i] === $values[$j]) {
                        ++$total;
                    }
                }
            }

            return $total;
        }
        $__custosEqualPairsTotal += $__custosEqualPairsPrior;
        $__custosEqualPairsCounts[$__custosEqualPairsHash] = $__custosEqualPairsPrior + 1;
    }

    return $__custosEqualPairsTotal;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
