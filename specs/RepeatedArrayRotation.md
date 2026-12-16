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

All roles use distinct ordinary locals. The builtin call has one ordinary positional argument.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the for statement.
- Severity: warning.
- Message: `Rotate a list with two slices: repeated shifts can become O(n) time with O(n) auxiliary space.`

## Fix

None. For a plain list of scalar or null values without references, reduce the step count modulo the list length and merge the slice after that offset with the slice before it into a fresh list, which takes O(n) time and O(n) extra memory instead of one shift per step. The rewrite is left to the developer because a safe automatic version would have to validate the whole input and keep the original loop as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.

The repetition loop may count down from the step parameter while the counter is greater than zero, decrementing once per iteration. Its body remains exactly the shift and append pair.
