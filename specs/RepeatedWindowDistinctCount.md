---
id: RepeatedWindowDistinctCount
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedWindowDistinctCount

## Summary

Maintain rolling integer frequencies instead of slicing and deduplicating every overlapping window.

## Detection

A named function with ordinary, nonreference array input and integer width parameters has exactly three statements: initialize a distinct local output to an empty array, iterate complete windows, and return the output. The for loop initializes a distinct counter to zero, continues while the counter is less than or equal to global count(input) minus width, and increments that counter. Its body only appends global count(array_unique(array_slice(input, counter, width))) to the output. The nested calls resolve to their global builtins, use ordinary positional arguments, and have no extra flags or arguments. Input, width, output and counter names differ and are not superglobals. The function does not return by reference, use variadic or default parameters, contain body comments, or run in a file using ticks.

## Exceptions (no report)

- E1. Different loop bounds, reference assignments, different slice offsets or lengths, explicit uniqueness modes or key-preservation flags, named arguments, unpacking, partial calls, shadowed functions and extra observable work are excluded.
- E2. Default array_unique comparison behavior must not be replaced for arbitrary PHP values.

## Report

- Range: the for loop.
- Severity: warning.
- Message: `Maintain rolling distinct counts: repeated slice deduplication can become expected O(n) time for integer windows.`

Here n is the input length and w is a positive window width. A rolling version normalizes positions using O(n) auxiliary storage and keeps a frequency table with at most w distinct keys. Returned counts are output rather than auxiliary storage. Hash access uses the expected constant-time model.

## Fix

No quick-fix. For a positive width and integer values held without references, copy the values into a list, count frequencies in the first window, then slide it: decrement the leaving value (dropping its entry at zero) and increment the entering one, adjusting the distinct count as entries appear and disappear. This takes expected O(n) time with O(n) extra memory for the list. The rewrite is left to the developer because a safe automatic version would have to validate every value and keep the original loop as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function distinctWindows(array $items, int $width)
{
    $result = [];
    <warning descr="Maintain rolling distinct counts: repeated slice deduplication can become expected O(n) time for integer windows.">for ($i = 0; $i <= count($items) - $width; ++$i) {
        $result[] = count(array_unique(array_slice($items, $i, $width)));
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
