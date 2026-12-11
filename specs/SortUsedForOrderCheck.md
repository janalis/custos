---
id: SortUsedForOrderCheck
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForOrderCheck

## Summary

Check neighboring integers instead of sorting a copy solely to test whether a list is already ordered.

## Detection

A named function with one ordinary, nonreference array parameter has exactly three statements: copy the parameter into a distinct local variable, call the global sort or rsort function with exactly that copy as one ordinary positional argument, and return a strict identity comparison between the copy and original parameter, in either operand order. The function does not return by reference, use a variadic or default parameter, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

Reference assignments, extra sort arguments, named arguments, unpacking, partial calls, shadowed functions, loose comparisons, reused copies, different operands and observable additional work are excluded. The rule does not claim that sorting arbitrary PHP values is equivalent to neighboring-value comparisons.

## Report

- Range: the sort call.
- Severity: warning.
- Message: `Check adjacent integers: sorting a copy can become an O(n) order check with O(1) auxiliary space.`

Here n is the input element count. The original operation includes a copy and sort; the replacement does not claim to change arbitrary mixed-value sort behavior.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Validate that keys are consecutive integers starting at zero, every value is an integer and no element is a reference. Check for nondecreasing neighbors for sort or nonincreasing neighbors for rsort. Empty and singleton integer lists return true. Complete input validation even after an out-of-order pair, so unsupported later values still execute the original algorithm. Nonlists, noninteger values and referenced cells run that original body after generated temporary references are released, preserving strict key and value comparisons. Fully qualified builtin validation prevents namespace shadowing. Eager input inspection requires risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function ordered(array $items)
{
    $copy = $items;
    <warning descr="Check adjacent integers: sorting a copy can become an O(n) order check with O(1) auxiliary space.">sort($copy)</warning>;

    return $copy === $items;
}
```

```php
<?php

function ordered(array $items)
{
    $__custosOrderExpected = 0;
    $__custosOrderHavePrevious = false;
    $__custosOrderOrdered = true;
    foreach ($items as $__custosOrderKey => $__custosOrderValue) {
        if (
            $__custosOrderKey !== $__custosOrderExpected
            || !\is_int($__custosOrderValue)
            || \ReflectionReference::fromArrayElement($items, $__custosOrderKey) !== null
        ) {
            unset(
                $__custosOrderKey,
                $__custosOrderValue,
                $__custosOrderExpected,
                $__custosOrderPrevious,
                $__custosOrderHavePrevious,
                $__custosOrderOrdered
            );
            $copy = $items;
            sort($copy);

            return $copy === $items;
        }
        if ($__custosOrderHavePrevious && $__custosOrderValue < $__custosOrderPrevious) {
            $__custosOrderOrdered = false;
        }
        $__custosOrderPrevious = $__custosOrderValue;
        $__custosOrderHavePrevious = true;
        ++$__custosOrderExpected;
    }

    return $__custosOrderOrdered;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
