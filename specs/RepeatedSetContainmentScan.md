---
id: RepeatedSetContainmentScan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedSetContainmentScan

## Summary

Index strict membership once when a pure function checks that every needle occurs in a haystack array.

## Detection

A named function with two ordinary, nonreference array parameters, needles followed by haystack, has exactly two statements: iterate needles by value without a key variable, then return true. The loop body only returns false when the negation of a global in_array call is true. That call has exactly three ordinary positional arguments: the current needle, the haystack parameter and literal true for strict comparison. Needles, haystack and current value names differ and are not superglobals. The function does not return by reference, use variadic or default parameters, contain body comments, or run in a file using ticks.

## Exceptions (no report)

Reference or keyed iteration, loose membership, different branches or returns, named arguments, unpacking, partial calls, shadowed functions and observable additional work are excluded. This is set containment: repeated needle values do not consume haystack occurrences.

## Report

- Range: the foreach loop.
- Severity: warning.
- Message: `Index strict membership once: repeated scans can become expected O(n+m) set containment checks.`

Here n is the needle count and m is the haystack count. Expected constant-time hash access assumes bounded scalar width; hashing and storing strings also costs their byte lengths. The index needs space proportional to distinct haystack values and their stored string bytes.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Empty needles return true without examining the haystack. Otherwise validate both arrays as integer or string values with no referenced elements. Build a haystack set using distinct integer and string key prefixes, then look up each needle without consuming entries. Preserve strict distinctions such as integer 1 versus string '1', binary strings and repeated needles. Any unsupported value or referenced cell runs the original function body after all generated temporary references are released. Fully qualified builtin validation prevents namespace shadowing. Extra set storage and eager input inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function containsAll(array $needles, array $haystack)
{
    <warning descr="Index strict membership once: repeated scans can become expected O(n+m) set containment checks.">foreach ($needles as $needle) {
        if (!in_array($needle, $haystack, true)) {
            return false;
        }
    }</warning>

    return true;
}
```

```php
<?php

function containsAll(array $needles, array $haystack)
{
    if ($needles === array()) {
        return true;
    }
    foreach ($needles as $__custosContainmentKey => $__custosContainmentValue) {
        if (
            (!\is_int($__custosContainmentValue) && !\is_string($__custosContainmentValue))
            || \ReflectionReference::fromArrayElement($needles, $__custosContainmentKey) !== null
        ) {
            unset(
                $__custosContainmentKey,
                $__custosContainmentValue,
                $__custosContainmentTypedKey,
                $__custosContainmentSeen
            );
            foreach ($needles as $needle) {
                if (!in_array($needle, $haystack, true)) {
                    return false;
                }
            }

            return true;
        }
    }
    unset($__custosContainmentKey, $__custosContainmentValue);
    $__custosContainmentSeen = array();
    foreach ($haystack as $__custosContainmentKey => $__custosContainmentValue) {
        if (
            (!\is_int($__custosContainmentValue) && !\is_string($__custosContainmentValue))
            || \ReflectionReference::fromArrayElement($haystack, $__custosContainmentKey) !== null
        ) {
            unset(
                $__custosContainmentKey,
                $__custosContainmentValue,
                $__custosContainmentTypedKey,
                $__custosContainmentSeen
            );
            foreach ($needles as $needle) {
                if (!in_array($needle, $haystack, true)) {
                    return false;
                }
            }

            return true;
        }
        $__custosContainmentTypedKey = (\is_int($__custosContainmentValue) ? 'i:' : 's:').$__custosContainmentValue;
        $__custosContainmentSeen[$__custosContainmentTypedKey] = true;
    }
    unset($__custosContainmentKey, $__custosContainmentValue);
    foreach ($needles as $__custosContainmentValue) {
        $__custosContainmentTypedKey = (\is_int($__custosContainmentValue) ? 'i:' : 's:').$__custosContainmentValue;
        if (!isset($__custosContainmentSeen[$__custosContainmentTypedKey])) {
            return false;
        }
    }

    return true;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
