---
id: RepeatedWindowSum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedWindowSum

## Summary

Maintain a rolling window total instead of copying and summing overlapping slices. For positive window widths, O(n*w) repeated work can become O(n) time with O(n) auxiliary space for normalized input values.

## Detection

The complete function has an ordinary array parameter followed by an integer width parameter, with no references, defaults or variadics. Its only statements initialize a distinct result variable to an empty array, run the counted loop and return the result.

The loop initializes a distinct counter to zero, increments it by one and continues while it is less than or equal to the input array's global count minus the width. Its only body statement appends the global sum of a global array slice whose input, offset and length are respectively the input array, counter and width. All calls use exact positional arguments, with no reference arguments or unpacking. The function does not return by reference or use superglobal variable cells.

## Exceptions (no report)

Changed inputs, different boundaries, flags, named arguments, unresolved builtins, other function bodies and aliased variable roles are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire counted loop.
- Severity: warning.
- Message: `Maintain a rolling window total: O(n*w) repeated slicing and summing can become O(n) time with O(n) auxiliary space.`

Here n is the input cardinality and w is a positive window width. Integer addition and subtraction have constant modeled cost. Auxiliary space excludes output.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. A positive width larger than the input returns an empty array. Otherwise validate that every input element is a nonnegative integer, no element is a referenced cell, and the total sum fits the integer range. Use the builtin reference reflection facility and check the remaining integer range before adding each value.

Normalize input values into insertion order without retaining their keys. Sum the initial full window, append its total, and slide by subtracting the departing value before adding the incoming value. Include the final full window. The normalized input uses O(n) additional memory, trading memory for reduced repeated work.

Zero or negative widths, unsupported values, referenced elements and a potentially overflowing total execute the original algorithm unchanged after releasing generated temporary values. Do not reassociate floating-point arithmetic or change overflow behavior. Generated local variables cannot collide with the original function. Additional memory and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function windows(array $values, int $width)
{
    $result = [];
    <warning descr="Maintain a rolling window total: O(n*w) repeated slicing and summing can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i <= count($values) - $width; ++$i) {
        $result[] = array_sum(array_slice($values, $i, $width));
    }</warning>

    return $result;
}
```

```php
<?php

function windows(array $values, int $width)
{
    if ($width <= 0) {
        unset(
            $__custosWindowValue,
            $__custosWindowKey,
            $__custosWindowTotal,
            $__custosWindowCount,
            $__custosWindowValues,
            $__custosWindowSum,
            $__custosWindowResult,
            $__custosWindowIndex
        );
        $result = [];
        for ($i = 0; $i <= count($values) - $width; ++$i) {
            $result[] = array_sum(array_slice($values, $i, $width));
        }

        return $result;
    }
    $__custosWindowCount = \count($values);
    if ($width > $__custosWindowCount) {
        return array();
    }
    $__custosWindowTotal = 0;
    foreach ($values as $__custosWindowKey => $__custosWindowValue) {
        if (
            !\is_int($__custosWindowValue)
            || $__custosWindowValue < 0
            || \ReflectionReference::fromArrayElement($values, $__custosWindowKey) !== null
            || $__custosWindowValue > \PHP_INT_MAX - $__custosWindowTotal
        ) {
            unset(
                $__custosWindowValue,
                $__custosWindowKey,
                $__custosWindowTotal,
                $__custosWindowCount,
                $__custosWindowValues,
                $__custosWindowSum,
                $__custosWindowResult,
                $__custosWindowIndex
            );
            $result = [];
            for ($i = 0; $i <= count($values) - $width; ++$i) {
                $result[] = array_sum(array_slice($values, $i, $width));
            }

            return $result;
        }
        $__custosWindowTotal += $__custosWindowValue;
    }
    $__custosWindowValues = \array_values($values);
    $__custosWindowSum = 0;
    for ($__custosWindowIndex = 0; $__custosWindowIndex < $width; $__custosWindowIndex++) {
        $__custosWindowSum += $__custosWindowValues[$__custosWindowIndex];
    }
    $__custosWindowResult = array($__custosWindowSum);
    for ($__custosWindowIndex = $width; $__custosWindowIndex < $__custosWindowCount; $__custosWindowIndex++) {
        $__custosWindowSum -= $__custosWindowValues[$__custosWindowIndex - $width];
        $__custosWindowSum += $__custosWindowValues[$__custosWindowIndex];
        $__custosWindowResult[] = $__custosWindowSum;
    }

    return $__custosWindowResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
