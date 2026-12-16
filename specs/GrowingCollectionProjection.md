---
id: GrowingCollectionProjection
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# GrowingCollectionProjection

## Summary

Review materializing an entire growing array just to inspect a count or one element.

## Detection

Require a proven native array that retains appended elements across loop iterations. Recognize immediate `count(array_keys(array))` or `count(array_values(array))`, and element zero of `array_keys`, `array_values` or `array_reverse`. Each native call must resolve globally and use exactly its ordinary positional input argument. Follow uniquely resolved wrappers with the same consumer role.

Repeated projection work follows the sum of retained array sizes. The diagnostic does not assert an unconditional quadratic bound.

## Exceptions (no report)

- E1. Exclude stable arrays, resets, references, unknown types, unresolved consumers and uncertain dispatch.
- E2. Exclude intermediate projection snapshots and complete projection output, which may be intentional.
- E3. This first version reports only proven cases.

## Report

- Range: the immediate count, element access or resolved wrapper call.
- Severity: warning.
- Message: `Avoid rebuilding growing collection projections for a count or one element.`

Disabled by default and selected by complexity analysis. Ordinary suppressions, baselines and exit behavior apply.

## Fix

None. Choose an incremental representation after checking keys, ordering and empty-array behavior.

## Options

None.

## PHP versions

Requires PHP 5.3 or later.

## Examples

```php
<?php

function keyCounts($parts)
{
    $items = [];
    foreach ($parts as $part) {
        $items[] = $part;
        <warning descr="Avoid rebuilding growing collection projections for a count or one element.">count(array_keys($items))</warning>;
    }
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
