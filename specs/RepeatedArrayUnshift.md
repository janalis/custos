---
id: RepeatedArrayUnshift
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedArrayUnshift

## Summary

Replace repeated prepending when a function only collects an array’s values in reverse order.

## Detection

A named function with one ordinary, nonreference array parameter has exactly three statements: initialize a separate local output to an empty array, iterate the input by value without a key variable, and return the output. The foreach body is exactly one global array_unshift call with two ordinary positional arguments: the output and current value. Input, output and value variables have distinct names. The function does not return by reference, use a variadic or default parameter, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

Reference iteration, keyed iteration, reused output arrays, observable loop bodies, alternate return values, shadowed functions, named arguments, unpacking and partial calls are excluded. Arbitrary array_unshift calls do not establish an equivalent reversal.

## Report

- Range: the foreach loop.
- Severity: warning.
- Message: `Reverse the array values directly: O(n²) repeated prepending becomes O(n) for a scalar array.`

Here n is the input array length.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Validate that each input value is scalar or null and no element is a reference. Reverse the global array_values result with the global array_reverse function, preserving reversed value order and producing zero-based list keys. Reset the result’s internal pointer to its first element, matching the prepended list, while preserving the caller’s input pointer. Unsupported arrays run the original function body after generated key and value temporaries are released. Fully qualified builtin names prevent namespace shadowing. Additional temporary storage and eager input inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function reversed(array $items)
{
    $result = [];
    <warning descr="Reverse the array values directly: O(n²) repeated prepending becomes O(n) for a scalar array.">foreach ($items as $value) {
        array_unshift($result, $value);
    }</warning>

    return $result;
}
```

```php
<?php

function reversed(array $items)
{
    foreach ($items as $__custosPrependKey => $__custosPrependValue) {
        if (
            (!\is_scalar($__custosPrependValue) && $__custosPrependValue !== null)
            || \ReflectionReference::fromArrayElement($items, $__custosPrependKey) !== null
        ) {
            unset($__custosPrependKey, $__custosPrependValue, $__custosPrependResult);
            $result = [];
            foreach ($items as $value) {
                array_unshift($result, $value);
            }

            return $result;
        }
    }
    unset($__custosPrependKey, $__custosPrependValue);
    $__custosPrependResult = \array_reverse(\array_values($items));
    \reset($__custosPrependResult);

    return $__custosPrependResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
