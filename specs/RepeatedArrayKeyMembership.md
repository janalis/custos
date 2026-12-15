---
id: RepeatedArrayKeyMembership
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedArrayKeyMembership

## Summary

Look up eligible native keys directly while retaining strict scans for numeric strings that PHP normalizes.

## Detection

A named function with ordinary, nonreference array parameters for needles and map has exactly three statements: initialize a distinct local output to an empty array, iterate needles by value without a key variable, and return the output. The loop body only appends global in_array(needle, array_keys(map), true). Both calls resolve to global builtins and have exactly their ordinary positional arguments, with literal true enabling strict membership. Needles, map, output and current needle names differ and are not superglobals. The function does not return by reference, use variadic or default parameters, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Reference or keyed iteration, different append or return values, loose membership, filtered array_keys calls, named arguments, unpacking, partial calls, shadowed functions and extra observable work are excluded.

## Report

- Range: the in_array call.
- Severity: warning.
- Message: `Look up integer and noncoercing string keys: eligible checks become expected O(1).`

Here n is the needle count and m is the map size. The original rebuilds and scans m keys per needle. Integer and noncoercing string needles use expected O(1) native lookup; other nonstring types are constant-time false. Coercing numeric strings retain the original O(m) scan per needle. Therefore all-eligible inputs take expected O(n), while all-coercing-string inputs retain O(n*m). Hashing and normalization also cost string byte lengths. Eligible lookups need only a constant number of temporary array entries; fallback retains the original scan storage.

## Fix

On PHP 8.0 or later, offer a safe expression-only quick-fix with no risky opt-in. Integer needles use the fully qualified array_key_exists call directly. A string needle qualifies for direct lookup only when the first key of the one-entry array built from that needle is strictly identical to the original string. If normalization would coerce the string to an integer, the original strict array_keys membership expression runs instead: internal arrays such as get_defined_vars results can contain raw numeric-string keys that direct array_key_exists cannot distinguish from integer keys. Preserve noncanonical numeric strings, integer-boundary strings, binary keys and the platform’s actual key rules. Every other needle, including a string that would be coerced and any non-key type such as a float, boolean, null, array or object, keeps the original strict membership expression, which never coerces and returns false for non-key types.

Write the condition on the assignment line and each branch on its own continuation line, one level deeper. Retain the original function, loop, variables and output assignment. Do not inspect or copy map values, so entries with null values still count as present and objects or references in the map retain their behavior. Preserve input pointers, reference cells, strict key types and local variable lifetimes. Fully qualified builtin names prevent namespace shadowing. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function keyMembership(array $needles, array $map)
{
    $result = [];
    foreach ($needles as $needle) {
        $result[] = <warning descr="Look up integer and noncoercing string keys: eligible checks become expected O(1).">in_array($needle, array_keys($map), true)</warning>;
    }

    return $result;
}
```

```php
<?php

function keyMembership(array $needles, array $map)
{
    $result = [];
    foreach ($needles as $needle) {
        $result[] = \is_int($needle) || \is_string($needle) && \array_key_first([$needle => true]) === $needle
            ? \array_key_exists($needle, $map)
            : in_array($needle, array_keys($map), true);
    }

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
