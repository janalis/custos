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

Different loop bounds, reference assignments, different slice offsets or lengths, explicit uniqueness modes or key-preservation flags, named arguments, unpacking, partial calls, shadowed functions and extra observable work are excluded. Default array_unique comparison behavior must not be replaced for arbitrary PHP values.

## Report

- Range: the for loop.
- Severity: warning.
- Message: `Maintain rolling distinct counts: repeated slice deduplication can become expected O(n) time for integer windows.`

Here n is the input length and w is a positive window width. The replacement normalizes positions using O(n) auxiliary storage and keeps a frequency table with at most w distinct keys. Returned counts are output rather than auxiliary storage. Hash access uses the expected constant-time model.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Nonpositive widths execute the original algorithm. Positive widths larger than the input length return an empty result without inspecting values. For other widths, validate all input values as integers with no referenced elements, then normalize their positional order. Count frequencies in the first window and update the distinct count while removing the outgoing value and adding the incoming value. Remove a frequency entry when it reaches zero so later occurrences become distinct again and stale keys do not accumulate. Preserve one result per complete window in original positional order, including sparse or string-keyed inputs. Unsupported values and references run the original body after generated temporary references are released, preserving default array_unique comparisons, warnings and errors. Fully qualified builtin validation prevents namespace shadowing. Extra storage and eager input inspection require risky-fix opt-in. No quick-fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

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
