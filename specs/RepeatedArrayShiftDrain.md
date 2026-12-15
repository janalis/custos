---
id: RepeatedArrayShiftDrain
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedArrayShiftDrain

## Summary

Replace repeated front removal when a function only drains an array into a fresh result list.

## Detection

A named function with one ordinary, nonreference array parameter has exactly three statements: initialize a separate local output to an empty array, drain the input while it is not empty, and return the output. The while condition is the negation of empty applied to the parameter. The loop body is exactly one ordinary append assignment to the output, whose value is the global array_shift call with one ordinary positional argument naming the input. The function does not return by reference, use a variadic or default parameter, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Other conditions, partial drains, reference assignments, reused output arrays, observable loop bodies, alternate return values, shadowed functions, named arguments, unpacking and partial calls are excluded.
- E2. The rule does not assume that arbitrary uses of array_shift can be replaced.

## Report

- Range: the while loop.
- Severity: warning.
- Message: `Collect the array values directly: O(n²) repeated front removal becomes O(n) for a scalar array.`

Here n is the input array length.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Validate that each value is scalar or null and no element is a reference. Return the global array_values result for supported arrays, retaining value order and producing zero-based list keys. Before that, reset the internal pointer of the function’s own copy of the input, so the result starts at its first element like a freshly appended list even when the input is already a list returned as is; the caller’s input pointer is untouched. Unsupported arrays release the generated key and value temporaries, then run the original function body unchanged. Fully qualified builtin names prevent namespace shadowing. Additional temporary storage and eager input inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function drain(array $items)
{
    $result = [];
    <warning descr="Collect the array values directly: O(n²) repeated front removal becomes O(n) for a scalar array.">while (!empty($items)) {
        $result[] = array_shift($items);
    }</warning>

    return $result;
}
```

```php
<?php

function drain(array $items)
{
    foreach ($items as $__custosKey => $__custosValue) {
        if (!\is_scalar($__custosValue ?? 0) || \ReflectionReference::fromArrayElement($items, $__custosKey) !== null) {
            unset($__custosKey, $__custosValue);
            $result = [];
            while (!empty($items)) {
                $result[] = array_shift($items);
            }

            return $result;
        }
    }
    \reset($items);

    return \array_values($items);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
