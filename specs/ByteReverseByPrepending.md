---
id: ByteReverseByPrepending
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# ByteReverseByPrepending

## Summary

Replace a pure byte-reversal loop that repeatedly copies an expanding string prefix.

## Detection

A named function with one ordinary, nonreference string parameter has exactly three statements: initialize a separate local output to an empty quoted string, iterate a zero-based counter over the input byte length, and return the output. The for loop has one zero initializer, one strict less-than condition against a global strlen call with one ordinary positional input argument, and one increment of the same counter. The body only assigns the input byte at that counter concatenated before the output back to the output. Input, output and counter names must differ. The function does not return by reference, use a variadic or default parameter, refer to superglobals, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Different loop bounds, reference assignments, observable loop bodies, reused outputs, alternate concatenation operands and shadowed or nonordinary strlen calls are excluded.
- E2. This rule recognizes byte reversal, not Unicode character reversal or arbitrary prefix-building algorithms.

## Report

- Range: the for loop.
- Severity: warning.
- Message: `Reverse the bytes directly: O(n²) prefix copying becomes O(n) time.`

Here n is the input byte length.

## Fix

On PHP 8.0 or later, replace the entire function body with a return of the fully qualified strrev call on the string parameter. This safe quick-fix needs no risky-fix opt-in. It preserves every byte, including NUL bytes, all 256 byte values, malformed UTF-8 and multibyte sequences; it does not promise Unicode character reversal. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function backwards(string $bytes)
{
    $result = '';
    <warning descr="Reverse the bytes directly: O(n²) prefix copying becomes O(n) time.">for ($i = 0; $i < strlen($bytes); ++$i) {
        $result = $bytes[$i].$result;
    }</warning>

    return $result;
}
```

```php
<?php

function backwards(string $bytes)
{
    return \strrev($bytes);
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
