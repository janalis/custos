---
id: SortUsedForDuplicateCheck
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForDuplicateCheck

## Summary

Track seen integers instead of sorting solely to detect duplicate values.

## Detection

A named function with one ordinary, nonreference array parameter contains exactly three statements: sort the parameter with the global sort or rsort call, scan adjacent sorted elements, and return false. Sorting has one ordinary positional argument and no explicit flags. The for loop initializes a distinct local counter to one, compares it strictly below the global count of the parameter using one ordinary positional argument, and increments the same counter. The loop body only returns true when the current element is strictly identical to its predecessor at counter minus one. The current element and its predecessor may be written on either side of that test. Input and counter names differ and are not superglobals. The function does not return by reference, use a variadic or default parameter, contain body comments, or run in a file using ticks.

## Exceptions (no report)

Reference assignments, different counter bounds, loose equality, nonadjacent elements, extra sort or count arguments, named arguments, unpacking, partial calls, shadowed builtins, alternate returns and additional observable work are excluded. The rule does not assume that sorting mixed PHP values is interchangeable with hashing.

## Report

- Range: the sort call.
- Severity: warning.
- Message: `Track seen integers: sorting for duplicates can become expected O(n) time with O(n) auxiliary space.`

Here n is the input element count. Integer hash-table access uses the expected constant-time model.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Validate every input value as an integer with no referenced element, while tracking integer values in a seen set. Record duplicate detection without returning early: unsupported later values must still execute the original algorithm. Return the recorded boolean after all values have been validated. Empty and singleton integer arrays return false. Keys do not affect the duplicate result because the original sort normalizes them before comparison. Unsupported values and references run the original body after generated temporary references are released, preserving native sorting, comparison behavior, warnings and exceptions. Fully qualified builtin validation prevents namespace shadowing. Extra set storage and eager input inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function duplicates(array $items)
{
    <warning descr="Track seen integers: sorting for duplicates can become expected O(n) time with O(n) auxiliary space.">sort($items)</warning>;
    for ($i = 1; $i < count($items); ++$i) {
        if ($items[$i] === $items[$i - 1]) {
            return true;
        }
    }

    return false;
}
```

```php
<?php

function duplicates(array $items)
{
    $__custosDuplicateSeen = array();
    $__custosDuplicateDuplicate = false;
    foreach ($items as $__custosDuplicateKey => $__custosDuplicateValue) {
        if (
            !\is_int($__custosDuplicateValue)
            || \ReflectionReference::fromArrayElement($items, $__custosDuplicateKey) !== null
        ) {
            unset($__custosDuplicateKey, $__custosDuplicateValue, $__custosDuplicateSeen, $__custosDuplicateDuplicate);
            sort($items);
            for ($i = 1; $i < count($items); ++$i) {
                if ($items[$i] === $items[$i - 1]) {
                    return true;
                }
            }

            return false;
        }
        if (isset($__custosDuplicateSeen[$__custosDuplicateValue])) {
            $__custosDuplicateDuplicate = true;
        }
        $__custosDuplicateSeen[$__custosDuplicateValue] = true;
    }

    return $__custosDuplicateDuplicate;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
