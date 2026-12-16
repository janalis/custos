---
id: GrowingStringReplacement
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingStringReplacement

## Summary

Report native replacement repeated over a string retaining nonempty loop-carried growth. Regional work counts examined source bytes and produced output bytes; match distribution affects work.

## Detection

Require a resolved global `str_replace` call with exactly three ordinary positional arguments: nonempty literal string search, literal string replacement, and proven growing native string subject. Growth must survive repeating iterations. Resolved forwarding helpers must preserve these literal and native-source requirements.

## Exceptions (no report)

- E1. Exclude unknown or reference-exposed input, resets, empty or unproven growth, one-time processing, unsupported arguments, and replacement result writeback into the growing subject.

## Report

Report the consuming call:

> Avoid repeatedly replacing text in a growing string; defer full-string work when possible.

## Fix

None. An application-specific rewrite must preserve zero-iteration behavior,
evaluation timing, errors, result values, and retained memory.

## Options

None. Disabled by default and included in complexity analysis.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
function replaced(array $items)
{
    $text = '';
    foreach ($items as $item) {
        $text .= 'x';
        $result = <warning descr="Avoid repeatedly replacing text in a growing string; defer full-string work when possible.">str_replace('x', 'y', $text)</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
