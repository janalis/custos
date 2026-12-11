---
id: QuadraticInversionCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# QuadraticInversionCount

## Summary

Count earlier larger values with compressed ranks instead of comparing every pair of positions. A Fenwick frequency tree can replace O(n²) pair comparisons with O(n log n) time and O(n) auxiliary space.

## Detection

The complete function has one ordinary array parameter without a reference, default or variadic binding and does not return by reference. Its only statements initialize a separate total to decimal integer zero, store the input's global count in a local bound, run the nested loops and return the total.

The outer loop starts its index at decimal integer zero, increments it by one and continues while it is less than the saved bound. The inner loop starts its separate index at outer-index plus decimal integer one, increments it by one and uses the same strict bound. Its only statement increments the total when the input value at the outer index is strictly greater than the input value at the inner index. No else or elseif branches are allowed.

Input, total, bound and both indexes are distinct ordinary variable cells, not superglobals or the reserved this variable. Array offsets use square brackets. The count call has exactly one positional input argument, with no names, references or unpacking.

## Exceptions (no report)

Other bodies, changed loop boundaries, shared variable roles, different comparisons, duplicate-inclusive comparisons, additional effects, unresolved count calls and reference parameters are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire outer counted loop.
- Severity: warning.
- Message: `Count earlier larger ranks: O(n²) pair comparisons can become O(n log n) time with O(n) auxiliary space.`

Here n is the input cardinality. Integer comparisons and index arithmetic have constant modeled cost.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. Use the original algorithm for fewer than two elements or the platform's maximum integer cardinality. Otherwise validate the complete input: keys must form the insertion-ordered integer list zero through n-1, every value must be an integer and no element may be referenced. Check references with the builtin reflection facility.

Sort a private copy, compress distinct values into ascending ranks and discard the sorting copy. Traverse the original list in order, finding each value's rank with binary search. A Fenwick frequency prefix including the current rank counts earlier values that are smaller or equal. Subtract it from the number of processed values to count earlier strictly larger values, excluding duplicates. Update the frequency tree only after counting those earlier values.

Check the remaining integer range before adding each contribution to the total. A potentially overflowing total runs the original body, retaining the original repeated-increment float behavior rather than approximating it with grouped additions. Guard the extra frequency slot and low-bit index updates before performing potentially out-of-range arithmetic. Prefix counts and processed counts remain bounded by actual input size.

Unsupported values, non-list keys, referenced cells and potential overflow run the original body after releasing generated temporary values. Preserve original errors, warnings, comparison coercions and object destruction order. Generated locals do not collide with the original function. Additional storage and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function inversions(array $values)
{
    $total = 0;
    $n = count($values);
    <warning descr="Count earlier larger ranks: O(n²) pair comparisons can become O(n log n) time with O(n) auxiliary space.">for ($i = 0; $i < $n; ++$i) {
        for ($j = $i + 1; $j < $n; ++$j) {
            if ($values[$i] > $values[$j]) {
                ++$total;
            }
        }
    }</warning>

    return $total;
}
```

```php
<?php

function inversions(array $values)
{
    $__custosInversionsCount = \count($values);
    if ($__custosInversionsCount < 2 || $__custosInversionsCount === \PHP_INT_MAX) {
        unset(
            $__custosInversionsCount,
            $__custosInversionsPosition,
            $__custosInversionsKey,
            $__custosInversionsValue,
            $__custosInversionsSorted,
            $__custosInversionsDistinct,
            $__custosInversionsSize,
            $__custosInversionsTree,
            $__custosInversionsProcessed,
            $__custosInversionsTotal,
            $__custosInversionsLeft,
            $__custosInversionsRight,
            $__custosInversionsMiddle,
            $__custosInversionsRank,
            $__custosInversionsPrefix,
            $__custosInversionsIndex,
            $__custosInversionsStep,
            $__custosInversionsLarger
        );
        $total = 0;
        $n = count($values);
        for ($i = 0; $i < $n; ++$i) {
            for ($j = $i + 1; $j < $n; ++$j) {
                if ($values[$i] > $values[$j]) {
                    ++$total;
                }
            }
        }

        return $total;
    }
    $__custosInversionsPosition = 0;
    foreach ($values as $__custosInversionsKey => $__custosInversionsValue) {
        if (
            $__custosInversionsKey !== $__custosInversionsPosition
            || !\is_int($__custosInversionsValue)
            || \ReflectionReference::fromArrayElement($values, $__custosInversionsKey) !== null
        ) {
            unset(
                $__custosInversionsCount,
                $__custosInversionsPosition,
                $__custosInversionsKey,
                $__custosInversionsValue,
                $__custosInversionsSorted,
                $__custosInversionsDistinct,
                $__custosInversionsSize,
                $__custosInversionsTree,
                $__custosInversionsProcessed,
                $__custosInversionsTotal,
                $__custosInversionsLeft,
                $__custosInversionsRight,
                $__custosInversionsMiddle,
                $__custosInversionsRank,
                $__custosInversionsPrefix,
                $__custosInversionsIndex,
                $__custosInversionsStep,
                $__custosInversionsLarger
            );
            $total = 0;
            $n = count($values);
            for ($i = 0; $i < $n; ++$i) {
                for ($j = $i + 1; $j < $n; ++$j) {
                    if ($values[$i] > $values[$j]) {
                        ++$total;
                    }
                }
            }

            return $total;
        }
        $__custosInversionsPosition++;
    }
    $__custosInversionsSorted = $values;
    \sort($__custosInversionsSorted);
    $__custosInversionsDistinct = array();
    foreach ($__custosInversionsSorted as $__custosInversionsValue) {
        if (
            $__custosInversionsDistinct === array()
            || $__custosInversionsValue !== $__custosInversionsDistinct[\count($__custosInversionsDistinct) - 1]
        ) {
            $__custosInversionsDistinct[] = $__custosInversionsValue;
        }
    }
    unset($__custosInversionsSorted);
    $__custosInversionsSize = \count($__custosInversionsDistinct);
    $__custosInversionsTree = \array_fill(0, $__custosInversionsSize + 1, 0);
    $__custosInversionsProcessed = 0;
    $__custosInversionsTotal = 0;
    foreach ($values as $__custosInversionsValue) {
        $__custosInversionsLeft = 0;
        $__custosInversionsRight = $__custosInversionsSize;
        while ($__custosInversionsLeft < $__custosInversionsRight) {
            $__custosInversionsMiddle = $__custosInversionsLeft + \intdiv(
                $__custosInversionsRight - $__custosInversionsLeft,
                2
            );
            if ($__custosInversionsDistinct[$__custosInversionsMiddle] < $__custosInversionsValue) {
                $__custosInversionsLeft = $__custosInversionsMiddle + 1;
            } else {
                $__custosInversionsRight = $__custosInversionsMiddle;
            }
        }
        $__custosInversionsRank = $__custosInversionsLeft + 1;
        $__custosInversionsPrefix = 0;
        $__custosInversionsIndex = $__custosInversionsRank;
        while ($__custosInversionsIndex > 0) {
            $__custosInversionsPrefix += $__custosInversionsTree[$__custosInversionsIndex];
            $__custosInversionsStep = $__custosInversionsIndex & (-$__custosInversionsIndex);
            $__custosInversionsIndex -= $__custosInversionsStep;
        }
        $__custosInversionsLarger = $__custosInversionsProcessed - $__custosInversionsPrefix;
        if ($__custosInversionsLarger > \PHP_INT_MAX - $__custosInversionsTotal) {
            unset(
                $__custosInversionsCount,
                $__custosInversionsPosition,
                $__custosInversionsKey,
                $__custosInversionsValue,
                $__custosInversionsSorted,
                $__custosInversionsDistinct,
                $__custosInversionsSize,
                $__custosInversionsTree,
                $__custosInversionsProcessed,
                $__custosInversionsTotal,
                $__custosInversionsLeft,
                $__custosInversionsRight,
                $__custosInversionsMiddle,
                $__custosInversionsRank,
                $__custosInversionsPrefix,
                $__custosInversionsIndex,
                $__custosInversionsStep,
                $__custosInversionsLarger
            );
            $total = 0;
            $n = count($values);
            for ($i = 0; $i < $n; ++$i) {
                for ($j = $i + 1; $j < $n; ++$j) {
                    if ($values[$i] > $values[$j]) {
                        ++$total;
                    }
                }
            }

            return $total;
        }
        $__custosInversionsTotal += $__custosInversionsLarger;
        $__custosInversionsIndex = $__custosInversionsRank;
        while ($__custosInversionsIndex <= $__custosInversionsSize) {
            $__custosInversionsTree[$__custosInversionsIndex]++;
            $__custosInversionsStep = $__custosInversionsIndex & (-$__custosInversionsIndex);
            if ($__custosInversionsStep > $__custosInversionsSize - $__custosInversionsIndex) {
                break;
            }
            $__custosInversionsIndex += $__custosInversionsStep;
        }
        $__custosInversionsProcessed++;
    }

    return $__custosInversionsTotal;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
