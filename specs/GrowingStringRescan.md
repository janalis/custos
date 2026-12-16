---
id: GrowingStringRescan
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingStringRescan

## Summary

Review repeated searches of a string that retains nonempty appended bytes across loop iterations.

## Detection

Require a proven native string with retained loop-carried nonempty growth. Recognize nonempty literal fragments, proven single bytes, and native-string fragments under a nonempty guard. A resolved native `str_contains`, `strpos`, `stripos` or `substr_count` inspects that growing string with a stable nonempty native-string needle. Recognize uniquely resolved project wrappers that preserve these argument roles.

The cost follows the sum of inspected bytes. Early matches and input contents can reduce work; no unconditional quadratic runtime is asserted.

## Exceptions (no report)

- E1. Exclude empty growth, resets, changing or possibly empty needles, unknown casts, references, unavailable helpers and uncertain dispatch.
- E2. Byte-length-only work and existing regex, hash or Unicode-prefix diagnostics are separate.
- E3. This first version requires proven growth and native types; uncertain paths do not produce a lower-confidence finding.

## Report

- Range: the search or resolved wrapper call.
- Severity: warning.
- Message: `Avoid repeatedly searching retained growing strings; work follows the sum of inspected bytes.`

Disabled by default and selected by complexity analysis. Ordinary suppressions, baselines and exit behavior apply.

## Fix

None. Incremental searching must preserve match boundaries and return behavior.

## Options

None.

## PHP versions

PHP 5.3 and later, subject to native function availability.

## Examples

```php
<?php

function searchParts($parts)
{
    $text = '';
    foreach ($parts as $part) {
        $text .= 'x';
        <warning descr="Avoid repeatedly searching retained growing strings; work follows the sum of inspected bytes.">strpos($text, 'needle')</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
