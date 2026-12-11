---
id: QuadraticNextGreaterElement
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticNextGreaterElement

## Summary

Replace repeated searches for the first later greater value with a monotonic stack.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(input), initializes an empty output array, and visits each index from zero in an outer counted loop. Each iteration initializes a candidate to null. An inner loop starts one index later and searches the remaining input. On a strictly greater value it assigns that value to the candidate and immediately breaks. The outer loop appends the candidate, and the callable returns the output.

All roles use distinct ordinary locals. Count resolves to the global builtin with one ordinary positional argument. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Resolve next-greater values with a monotonic stack: quadratic searches can become O(n) time with O(n) auxiliary space.`

## Fix

Offer a risky monotonic-stack optimization on PHP 8.0 or later. Validate the entire input as a native integer list without reference cells. Other arrays execute the original body after every generated temporary has been cleared, preserving comparisons, warnings, errors and object lifetimes.

Initialize every output position to null. Keep unresolved input positions on a decreasing stack. A new value resolves and removes every stack position having a strictly smaller value, then joins the stack itself. Equal values do not resolve each other. Each position is pushed and removed at most once. Preserve the first later greater value, output order, null for unresolved positions, empty input, keys and input pointers. Earlier inspection and extra storage require risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

## Examples

```php
<?php

function nextGreater(array $values)
{
    $size = count($values);
    $out = [];
    <warning descr="Resolve next-greater values with a monotonic stack: quadratic searches can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; ++$i) {
        $next = null;
        for ($j = $i + 1; $j < $size; ++$j) {
            if ($values[$j] > $values[$i]) {
                $next = $values[$j];
                break;
            }
        }
        $out[] = $next;
    }</warning>

    return $out;
}
```

```php
<?php

function nextGreater(array $values)
{
    $__custosNextGreater43_0Count = \count($values);
    $__custosNextGreater43_0Ok = true;
    $__custosNextGreater43_0Ordinal = 0;
    foreach ($values as $__custosNextGreater43_0Key => $__custosNextGreater43_0Value) {
        if (
            $__custosNextGreater43_0Key !== $__custosNextGreater43_0Ordinal
            || !\is_int($__custosNextGreater43_0Value)
            || \ReflectionReference::fromArrayElement($values, $__custosNextGreater43_0Key) !== null
        ) {
            $__custosNextGreater43_0Ok = false;
            break;
        }
        $__custosNextGreater43_0Ordinal++;
    }
    unset($__custosNextGreater43_0Key, $__custosNextGreater43_0Value);
    if ($__custosNextGreater43_0Ok) {
        $out = \array_fill(0, $__custosNextGreater43_0Count, null);
        $__custosNextGreater43_0Stack = array();
        $__custosNextGreater43_0Top = 0;
        foreach ($values as $__custosNextGreater43_0Key => $__custosNextGreater43_0Value) {
            while (
                $__custosNextGreater43_0Top > 0
                && $values[$__custosNextGreater43_0Stack[$__custosNextGreater43_0Top - 1]] < $__custosNextGreater43_0Value
            ) {
                $__custosNextGreater43_0Top--;
                $__custosNextGreater43_0Position = $__custosNextGreater43_0Stack[$__custosNextGreater43_0Top];
                $out[$__custosNextGreater43_0Position] = $__custosNextGreater43_0Value;
                unset($__custosNextGreater43_0Stack[$__custosNextGreater43_0Top]);
            }
            $__custosNextGreater43_0Stack[$__custosNextGreater43_0Top] = $__custosNextGreater43_0Key;
            $__custosNextGreater43_0Top++;
        }
        unset(
            $__custosNextGreater43_0Count,
            $__custosNextGreater43_0Ordinal,
            $__custosNextGreater43_0Key,
            $__custosNextGreater43_0Value,
            $__custosNextGreater43_0Ok,
            $__custosNextGreater43_0Stack,
            $__custosNextGreater43_0Top,
            $__custosNextGreater43_0Position
        );

        return $out;
    }
    unset(
        $__custosNextGreater43_0Count,
        $__custosNextGreater43_0Ordinal,
        $__custosNextGreater43_0Key,
        $__custosNextGreater43_0Value,
        $__custosNextGreater43_0Ok,
        $__custosNextGreater43_0Stack,
        $__custosNextGreater43_0Top,
        $__custosNextGreater43_0Position
    );

    $size = count($values);
    $out = [];
    for ($i = 0; $i < $size; ++$i) {
        $next = null;
        for ($j = $i + 1; $j < $size; ++$j) {
            if ($values[$j] > $values[$i]) {
                $next = $values[$j];
                break;
            }
        }
        $out[] = $next;
    }

    return $out;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
