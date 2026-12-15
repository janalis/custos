---
id: RepeatedStringSliceDrain
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# RepeatedStringSliceDrain

## Summary

Split a string into bytes once instead of repeatedly copying its shrinking suffix. The recognized byte-draining algorithm can improve from O(n²) to O(n) time, where n is the input byte length.

## Detection

The complete function has one ordinary string parameter, with no reference, default or variadic binding, and does not return by reference. Its only statements initialize a separate local result array to empty, run the while loop and return that result.

The loop continues while the input parameter is strictly different from the empty string, compared in either operand order. Its body has exactly two statements, in order: append the parameter's byte at integer index zero to the result, then assign the global substr of that parameter at integer offset one back to the parameter. The substr call has exactly two positional arguments, with no reference arguments, names or unpacking. Input and output variables must not be superglobals or the reserved this variable.

## Exceptions (no report)

- E1. Other function bodies, changed ordering, different indexes, offsets, comparisons, legacy curly-brace offsets, string operations, unresolved or shadowed substr calls and aliased variable roles are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire while loop.
- Severity: warning.
- Message: `Split the string into bytes once: O(n²) repeated suffix copying can become O(n) time.`

## Fix

Offer a safe quick-fix replacing the function body's statements when there are no comments or ticks. Return an empty array for an empty parameter; otherwise return the global str_split of the parameter with its default one-byte split length. The explicit empty guard preserves empty-array behavior on PHP 8.0 and 8.1 as well as newer versions.

Preserve byte values exactly, including NUL bytes, invalid text encodings and the individual bytes of multibyte text. Do not replace byte indexing with Unicode character or grapheme iteration. The isolated function has no externally observable local assignments; the parameter is passed by value, and no generated variables are introduced.

## Options

None.

## PHP versions

PHP 8.0 and newer only.

## Examples

```php
<?php

function bytes(string $remaining)
{
    $result = [];
    <warning descr="Split the string into bytes once: O(n²) repeated suffix copying can become O(n) time.">while ('' !== $remaining) {
        $result[] = $remaining[0];
        $remaining = substr($remaining, 1);
    }</warning>

    return $result;
}
```

```php
<?php

function bytes(string $remaining)
{
    return $remaining === '' ? [] : \str_split($remaining);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
