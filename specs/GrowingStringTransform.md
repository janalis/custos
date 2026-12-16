---
id: GrowingStringTransform
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingStringTransform

## Summary

Report repeated whole-string transformations of native strings retaining
loop-carried nonempty append growth. The modeled region counts processed and
produced bytes across calls. It does not assert a universal whole-function
quadratic bound or equivalent incremental transformation.

## Detection

Require proven native string state, nonempty append growth retained across a
repeating loop, and a resolved global `strrev`, `str_rot13`, `bin2hex`, or
`base64_encode` call. The call has exactly one ordinary positional argument
referring to the growing string. Ordinary by-value aliases, constant paths,
and uniquely resolved forwarding helpers may preserve the connection.

The transformed result must not replace the growing source or otherwise
reset its retained accumulation. A fresh or overwritten string does not
establish loop-carried growth.

## Exceptions (no report)

- E1. Exclude zero-length or unproven growth, nonstring input, casts with unproven semantics, writeback to the growing source, fresh state each iteration, one-time processing, reference uncertainty, ambiguous dispatch, unsupported arguments, and incomplete analysis.
- E2. Do not emit conditional informational findings.

## Report

Report the transformation call:

> Avoid repeatedly transforming a growing string; defer full-string work when possible.

The region estimate counts processed and produced bytes across calls. Output
encoding factors do not turn this into a proof about the complete function.

## Fix

None. Intermediate outputs may be observable, and some transformations do not
compose in append order.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function reversedPrefixes(array $pieces)
{
    $text = '';
    foreach ($pieces as $piece) {
        if (is_string($piece) && '' !== $piece) {
            $text .= $piece;
            echo <warning descr="Avoid repeatedly transforming a growing string; defer full-string work when possible.">strrev($text)</warning>;
        }
    }
}
```

```php
function replaceDuringCollection(array $pieces)
{
    $text = '';
    foreach ($pieces as $piece) {
        if (is_string($piece)) {
            $text .= $piece;
            $text = strrev($text);
        }
    }
}
```

The second example writes back the transformed value, so this rule does not
claim retained append growth.

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
