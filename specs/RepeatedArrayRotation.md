---
id: RepeatedArrayRotation
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedArrayRotation

## Summary

Replace repeated shift-and-append array rotations with two slices and one fresh merge.

## Detection

A function, method or block closure takes an ordinary array parameter and an ordinary integer steps parameter. Its complete body runs a counted loop from zero while the index is less than steps. Each iteration assigns the resolved global array_shift(input) to a fresh first-value local, then appends that local to the same input. The callable returns the input array.

All roles use distinct ordinary locals. The builtin call has one ordinary positional argument. References, defaults, variadics, extra statements, alternate loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the for statement.
- Severity: warning.
- Message: `Rotate a list with two slices: repeated shifts can become O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky slice optimization on PHP 8.0 or later. Require at least two steps and at least two input entries, and validate the entire input as a list of nonreference scalar or null cells. Other inputs execute the original body after generated temporaries have been cleared, preserving key normalization, coercions, errors and object lifetimes.

Reduce the steps modulo the list length, merge the suffix slice with the prefix slice into a fresh list, and reset its pointer to the first entry. A modulo-zero rotation still produces a fresh result with its pointer at the first entry, as repeated shifts do. Preserve values, output order, numeric keys and the caller's input pointer. Earlier inspection and extra storage require risky opt-in. Fresh local names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

## Examples

```php
<?php

function rotateList(array $values, int $steps)
{
    <warning descr="Rotate a list with two slices: repeated shifts can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $steps; ++$i) {
        $first = array_shift($values);
        $values[] = $first;
    }</warning>

    return $values;
}
```

```php
<?php

function rotateList(array $values, int $steps)
{
    $__custosRotation54_0Count = \count($values);
    $__custosRotation54_0Ok = $__custosRotation54_0Count >= 2 && $steps >= 2;
    $__custosRotation54_0Ordinal = 0;
    if ($__custosRotation54_0Ok) {
        foreach ($values as $__custosRotation54_0Key => $__custosRotation54_0Value) {
            if (
                $__custosRotation54_0Key !== $__custosRotation54_0Ordinal
                || (!\is_scalar($__custosRotation54_0Value) && $__custosRotation54_0Value !== null)
                || \ReflectionReference::fromArrayElement($values, $__custosRotation54_0Key) !== null
            ) {
                $__custosRotation54_0Ok = false;
                break;
            }
            $__custosRotation54_0Ordinal++;
        }
        unset($__custosRotation54_0Key, $__custosRotation54_0Value);
    }
    if ($__custosRotation54_0Ok) {
        $__custosRotation54_0Offset = $steps % $__custosRotation54_0Count;
        $values = \array_merge(
            \array_slice($values, $__custosRotation54_0Offset),
            \array_slice($values, 0, $__custosRotation54_0Offset)
        );
        \reset($values);
        unset(
            $__custosRotation54_0Count,
            $__custosRotation54_0Ordinal,
            $__custosRotation54_0Key,
            $__custosRotation54_0Value,
            $__custosRotation54_0Ok,
            $__custosRotation54_0Offset
        );

        return $values;
    }
    unset(
        $__custosRotation54_0Count,
        $__custosRotation54_0Ordinal,
        $__custosRotation54_0Key,
        $__custosRotation54_0Value,
        $__custosRotation54_0Ok,
        $__custosRotation54_0Offset
    );

    for ($i = 0; $i < $steps; ++$i) {
        $first = array_shift($values);
        $values[] = $first;
    }

    return $values;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.

The repetition loop may count down from the step parameter while the counter is greater than zero, decrementing once per iteration. Its body remains exactly the shift and append pair.
