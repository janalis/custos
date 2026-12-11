---
id: SortUsedForMedian
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForMedian

## Summary

Select the requested middle order statistic instead of sorting the entire array. Deterministic median-of-medians selection can replace O(n log n) full sorting with worst-case O(n) time and O(n) auxiliary space.

## Detection

The complete function has one ordinary array parameter without a reference, default or variadic binding and does not return by reference. Its only statements call the global sort or rsort on that parameter with default flags, then return the parameter's element at the global intdiv of its global count by the decimal integer two.

Every call has exact positional arguments, with no names, references or unpacking. The returned offset uses ordinary square brackets. The parameter is neither a superglobal nor the reserved this variable.

## Exceptions (no report)

Other bodies, retained sorted inputs, different ranks, arithmetic means, explicit sort flags, unresolved or shadowed builtins and reference parameters are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the sort or rsort call.
- Severity: warning.
- Message: `Select the middle value directly: O(n log n) full sorting can become worst-case O(n) time with O(n) auxiliary space.`

Here n is input cardinality. Integer comparisons have constant modeled cost. For even arrays this preserves the original direction's indexed middle value, rather than averaging the two middle values.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. For empty arrays, noninteger values or referenced cells, execute the original body after releasing generated temporary values. Check references with the builtin reflection facility. Preserve empty-input warnings, unsupported comparisons, errors, reference behavior and object destruction order.

For a nonempty reference-free integer array, normalize its values into insertion order. Ascending order selects rank floor(n/2); descending order selects rank n-1-floor(n/2) in ascending order. Use a private static local selector receiving itself explicitly as its recursive selector argument, with no self-referential capture and no global function declaration.

The selector sorts only groups of at most five values, recursively selects a median-of-medians pivot, and partitions values into lower, equal and upper regions. Return the pivot when the requested rank falls in its equal region. Otherwise continue iteratively on the selected lower or upper partition, adjusting the rank when moving upward. Release discarded partitions and temporary median storage. This preserves duplicate multiplicities, negative and extreme integers, and has worst-case linear time and linear auxiliary space.

Generated locals do not collide with the original function. Additional storage and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function middle(array $values)
{
    <warning descr="Select the middle value directly: O(n log n) full sorting can become worst-case O(n) time with O(n) auxiliary space.">sort($values)</warning>;

    return $values[intdiv(count($values), 2)];
}
```

```php
<?php

function middle(array $values)
{
    $__custosMedianCount = \count($values);
    if ($__custosMedianCount === 0) {
        unset($__custosMedianCount, $__custosMedianValue, $__custosMedianKey, $__custosMedianSelect);
        sort($values);

        return $values[intdiv(count($values), 2)];
    }
    foreach ($values as $__custosMedianKey => $__custosMedianValue) {
        if (
            !\is_int($__custosMedianValue)
            || \ReflectionReference::fromArrayElement($values, $__custosMedianKey) !== null
        ) {
            unset($__custosMedianCount, $__custosMedianValue, $__custosMedianKey, $__custosMedianSelect);
            sort($values);

            return $values[intdiv(count($values), 2)];
        }
    }
    $__custosMedianSelect = static function ($__custosMedianSelf, array $__custosMedianItems, int $__custosMedianRank) {
        while (true) {
            $__custosMedianCount = \count($__custosMedianItems);
            if ($__custosMedianCount <= 5) {
                \sort($__custosMedianItems);

                return $__custosMedianItems[$__custosMedianRank];
            }
            $__custosMedianMedians = array();
            $__custosMedianGroup = array();
            foreach ($__custosMedianItems as $__custosMedianValue) {
                $__custosMedianGroup[] = $__custosMedianValue;
                if (\count($__custosMedianGroup) === 5) {
                    \sort($__custosMedianGroup);
                    $__custosMedianMedians[] = $__custosMedianGroup[2];
                    $__custosMedianGroup = array();
                }
            }
            if ($__custosMedianGroup !== array()) {
                \sort($__custosMedianGroup);
                $__custosMedianMedians[] = $__custosMedianGroup[\intdiv(\count($__custosMedianGroup), 2)];
            }
            $__custosMedianPivot = $__custosMedianSelf(
                $__custosMedianSelf,
                $__custosMedianMedians,
                \intdiv(\count($__custosMedianMedians), 2)
            );
            unset($__custosMedianMedians, $__custosMedianGroup);
            $__custosMedianLess = array();
            $__custosMedianGreater = array();
            $__custosMedianEqual = 0;
            foreach ($__custosMedianItems as $__custosMedianValue) {
                if ($__custosMedianValue < $__custosMedianPivot) {
                    $__custosMedianLess[] = $__custosMedianValue;
                } elseif ($__custosMedianValue > $__custosMedianPivot) {
                    $__custosMedianGreater[] = $__custosMedianValue;
                } else {
                    $__custosMedianEqual++;
                }
            }
            $__custosMedianLessCount = \count($__custosMedianLess);
            if ($__custosMedianRank < $__custosMedianLessCount) {
                $__custosMedianItems = $__custosMedianLess;
                unset($__custosMedianLess, $__custosMedianGreater);
                continue;
            }
            if ($__custosMedianRank < $__custosMedianLessCount + $__custosMedianEqual) {
                unset($__custosMedianLess, $__custosMedianGreater);

                return $__custosMedianPivot;
            }
            $__custosMedianRank -= $__custosMedianLessCount + $__custosMedianEqual;
            $__custosMedianItems = $__custosMedianGreater;
            unset($__custosMedianLess, $__custosMedianGreater);
        }
    };

    return $__custosMedianSelect($__custosMedianSelect, \array_values($values), \intdiv($__custosMedianCount, 2));
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
