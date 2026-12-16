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

All roles use distinct ordinary locals. Strlen resolves to the global builtin with one ordinary positional argument.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Track last byte positions to avoid rescanning distinct-byte windows.`

The byte alphabet has only 256 values, so the original inner scan stops after at most 257 byte checks. Its bound is O(256n), already O(n) for a fixed byte alphabet. This rule offers a constant-factor optimization by avoiding repeated scans; it does not claim an asymptotic improvement.

## Fix

Offer a risky sliding-window optimization on PHP 8.0 or later. Use a 256-entry table of last byte positions, initialized to minus one. For each ordinal byte, move the window start past its previous occurrence only when that occurrence lies in the current window. Update the byte's last position and the greatest window length. Treat input as bytes, preserving NUL, all byte values, invalid UTF-8 and empty input. The answer is a byte length, not a Unicode character or grapheme count.

Preserve the original string parameter and callable signature. Fresh local names avoid source locals and nested captures; the temporaries hold only integers and the byte table, so they are left to end with the function's scope. The additional byte table and changed evaluation schedule require risky opt-in.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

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
    $__custosCount = \strlen($text);
    $__custosLast = \array_fill(0, 256, -1);
    $__custosLeft = 0;
    $best = 0;
    for ($__custosPosition = 0; $__custosPosition < $__custosCount; ++$__custosPosition) {
        $__custosByte = \ord($text[$__custosPosition]);
        if ($__custosLast[$__custosByte] >= $__custosLeft) {
            $__custosLeft = $__custosLast[$__custosByte] + 1;
        }
        $__custosLast[$__custosByte] = $__custosPosition;
        $__custosLength = $__custosPosition - $__custosLeft + 1;
        if ($__custosLength > $best) {
            $best = $__custosLength;
        }
    }

    return $best;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
