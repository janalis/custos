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

Exclude loose equality, different accumulation, reference iteration, extra work and unrecognized algorithms. This rule counts the entire Cartesian product, including all duplicate multiplicities.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Count right-side frequencies: O(n*m) strict comparisons become expected O(n+m) time with O(m) auxiliary space; retain full Cartesian duplicate multiplicities.`

The dimensions n and m count left and right entries. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

On PHP 8.0 and later, offer a risky guarded whole-function rewrite accepting only nonreferenced integer and string elements. Fully validate both arrays before producing an early result. Type-prefixed right-side frequencies preserve strict integer versus numeric-string identity. Add the right-side frequency for every left occurrence, retaining full Cartesian multiplicities and ignoring original array keys. Check every addition against the platform integer maximum; on overflow, execute the original body to preserve its integer-to-float behavior. Release all generated temporaries before fallback for unsupported types, references or overflow. Eager validation and extra memory require risky-fix opt-in.

## Options

None.

## PHP versions

Reporting has no version restriction. Quick-fixes require PHP 8.0 or later.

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

```php
<?php

function matchingPairs(array $left, array $right)
{
    foreach ($left as $__custosNestedPairsKey => $__custosNestedPairsValue) {
        if (
            (!\is_int($__custosNestedPairsValue) && !\is_string($__custosNestedPairsValue))
            || \ReflectionReference::fromArrayElement($left, $__custosNestedPairsKey) !== null
        ) {
            unset(
                $__custosNestedPairsCounts,
                $__custosNestedPairsKey,
                $__custosNestedPairsValue,
                $__custosNestedPairsHash,
                $__custosNestedPairsPrior,
                $__custosNestedPairsTotal
            );
            $total = 0;
            foreach ($left as $a) {
                foreach ($right as $b) {
                    if ($a === $b) {
                        ++$total;
                    }
                }
            }

            return $total;
        }
    }
    foreach ($right as $__custosNestedPairsKey => $__custosNestedPairsValue) {
        if (
            (!\is_int($__custosNestedPairsValue) && !\is_string($__custosNestedPairsValue))
            || \ReflectionReference::fromArrayElement($right, $__custosNestedPairsKey) !== null
        ) {
            unset(
                $__custosNestedPairsCounts,
                $__custosNestedPairsKey,
                $__custosNestedPairsValue,
                $__custosNestedPairsHash,
                $__custosNestedPairsPrior,
                $__custosNestedPairsTotal
            );
            $total = 0;
            foreach ($left as $a) {
                foreach ($right as $b) {
                    if ($a === $b) {
                        ++$total;
                    }
                }
            }

            return $total;
        }
    }
    $__custosNestedPairsCounts = array();
    foreach ($right as $__custosNestedPairsValue) {
        $__custosNestedPairsHash = (\is_int($__custosNestedPairsValue) ? 'i:' : 's:').$__custosNestedPairsValue;
        $__custosNestedPairsCounts[$__custosNestedPairsHash] = isset(
            $__custosNestedPairsCounts[$__custosNestedPairsHash]
        ) ? $__custosNestedPairsCounts[$__custosNestedPairsHash] + 1 : 1;
    }
    $__custosNestedPairsTotal = 0;
    foreach ($left as $__custosNestedPairsValue) {
        $__custosNestedPairsHash = (\is_int($__custosNestedPairsValue) ? 'i:' : 's:').$__custosNestedPairsValue;
        $__custosNestedPairsPrior = isset(
            $__custosNestedPairsCounts[$__custosNestedPairsHash]
        ) ? $__custosNestedPairsCounts[$__custosNestedPairsHash] : 0;
        if ($__custosNestedPairsPrior > \PHP_INT_MAX - $__custosNestedPairsTotal) {
            unset(
                $__custosNestedPairsCounts,
                $__custosNestedPairsKey,
                $__custosNestedPairsValue,
                $__custosNestedPairsHash,
                $__custosNestedPairsPrior,
                $__custosNestedPairsTotal
            );
            $total = 0;
            foreach ($left as $a) {
                foreach ($right as $b) {
                    if ($a === $b) {
                        ++$total;
                    }
                }
            }

            return $total;
        }
        $__custosNestedPairsTotal += $__custosNestedPairsPrior;
    }

    return $__custosNestedPairsTotal;
}
```

## Divergences

Native custos rule; no upstream counterpart or conformance requirement.
