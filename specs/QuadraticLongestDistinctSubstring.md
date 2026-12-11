---
id: QuadraticLongestDistinctSubstring
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticLongestDistinctSubstring

## Summary

Replace repeated distinct-byte substring scans with a sliding window of last positions.

## Detection

A function, method or block closure takes one ordinary string parameter. Its complete body caches strlen(input), initializes the best length to zero, and visits each starting index in an outer counted loop. Each outer iteration creates an empty seen array. An inner counted loop starts at the outer index. It breaks when isset(seen[input[index]]) is true; otherwise it marks that byte true and, when index minus start plus one exceeds the best length, assigns that length to the best. The callable returns the best length.

All roles use distinct ordinary locals. Strlen resolves to the global builtin with one ordinary positional argument. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Track last byte positions to avoid rescanning distinct-byte windows.`

The byte alphabet has only 256 values, so the original inner scan stops after at most 257 byte checks. Its bound is O(256n), already O(n) for a fixed byte alphabet. This rule offers a constant-factor optimization by avoiding repeated scans; it does not claim an asymptotic improvement.

## Fix

Offer a risky sliding-window optimization on PHP 8.0 or later. Use a 256-entry table of last byte positions, initialized to minus one. For each ordinal byte, move the window start past its previous occurrence only when that occurrence lies in the current window. Update the byte's last position and the greatest window length. Treat input as bytes, preserving NUL, all byte values, invalid UTF-8 and empty input. The answer is a byte length, not a Unicode character or grapheme count.

Preserve the original string parameter and callable signature. Fresh local names avoid source locals and nested captures, and temporaries are cleared before returning. The additional byte table and changed evaluation schedule require risky opt-in.

## Options

None.

## PHP versions

PHP 8.0 and later.

## Examples

```php
<?php

function distinctLength(string $text)
{
    $size = strlen($text);
    $best = 0;
    <warning descr="Track last byte positions to avoid rescanning distinct-byte windows.">for ($i = 0; $i < $size; ++$i) {
        $seen = [];
        for ($j = $i; $j < $size; ++$j) {
            if (isset($seen[$text[$j]])) {
                break;
            }
            $seen[$text[$j]] = true;
            if ($j - $i + 1 > $best) {
                $best = $j - $i + 1;
            }
        }
    }</warning>

    return $best;
}
```

```php
<?php

function distinctLength(string $text)
{
    $__custosDistinct45_0Count = \strlen($text);
    $__custosDistinct45_0Last = \array_fill(0, 256, -1);
    $__custosDistinct45_0Left = 0;
    $best = 0;
    for ($__custosDistinct45_0Position = 0; $__custosDistinct45_0Position < $__custosDistinct45_0Count; $__custosDistinct45_0Position++) {
        $__custosDistinct45_0Byte = \ord($text[$__custosDistinct45_0Position]);
        if ($__custosDistinct45_0Last[$__custosDistinct45_0Byte] >= $__custosDistinct45_0Left) {
            $__custosDistinct45_0Left = $__custosDistinct45_0Last[$__custosDistinct45_0Byte] + 1;
        }
        $__custosDistinct45_0Last[$__custosDistinct45_0Byte] = $__custosDistinct45_0Position;
        $__custosDistinct45_0Length = $__custosDistinct45_0Position - $__custosDistinct45_0Left + 1;
        if ($__custosDistinct45_0Length > $best) {
            $best = $__custosDistinct45_0Length;
        }
    }
    unset(
        $__custosDistinct45_0Count,
        $__custosDistinct45_0Last,
        $__custosDistinct45_0Left,
        $__custosDistinct45_0Position,
        $__custosDistinct45_0Byte,
        $__custosDistinct45_0Length
    );

    return $best;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
