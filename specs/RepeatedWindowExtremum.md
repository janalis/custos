---
id: RepeatedWindowExtremum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedWindowExtremum

## Summary

Maintain a monotonic queue instead of copying and scanning every overlapping window for its minimum or maximum. For positive window widths, O(n*w) repeated work can become amortized O(n) time with O(n) auxiliary space.

## Detection

The complete function has an ordinary array parameter followed by an integer width parameter, with no references, defaults or variadics. Its only statements initialize a distinct result variable to an empty array, run the counted loop and return the result.

The loop initializes a distinct counter to zero, increments it by one and continues while it is less than or equal to the input array's global count minus the width. Its only body statement appends the global minimum or maximum of a global array slice whose input, offset and length are respectively the input array, counter and width. All calls have exact positional arguments, with no unpacking or reference arguments. The function does not return by reference or use superglobal variable cells.

## Exceptions (no report)

Changed inputs, different boundaries, flags, named arguments, unresolved builtins, different function bodies and aliased variable roles are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire counted loop.
- Severity: warning.
- Message: `Maintain a monotonic window queue: O(n*w) repeated slicing and extremum scans can become amortized O(n) time with O(n) auxiliary space.`

Here n is the input cardinality and w is a positive window width. Integer comparisons have constant modeled cost. Auxiliary space excludes output.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. A positive width larger than the input returns an empty array. Otherwise require all input elements to be integers with no referenced cells, checking references with the builtin reflection facility. Normalize input values into insertion order, without retaining their keys.

Maintain candidate indexes in a monotonic queue. Remove expired indexes from its front without shifting or reindexing the queue. Remove dominated candidates from its back, append the current index, and emit the front value for every complete window. Both the first and final full windows are included. Every index enters and leaves at most once, giving amortized O(n) time. Normalized input and queue storage use O(n) extra memory. Equal integer extrema preserve the same scalar result regardless of which matching candidate is retained.

Zero or negative widths, noninteger values and referenced elements execute the original algorithm unchanged after releasing all generated temporary values. Preserve unsupported comparisons, warnings, empty-slice exceptions and object behavior rather than approximating them. Generated locals cannot collide with the original function. Additional memory and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function window_minima(array $values, int $width)
{
    $result = [];
    <warning descr="Maintain a monotonic window queue: O(n*w) repeated slicing and extremum scans can become amortized O(n) time with O(n) auxiliary space.">for ($i = 0; $i <= count($values) - $width; ++$i) {
        $result[] = min(array_slice($values, $i, $width));
    }</warning>

    return $result;
}
```

```php
<?php

function window_minima(array $values, int $width)
{
    if ($width <= 0) {
        unset(
            $__custosWindowExtremumValue,
            $__custosWindowExtremumKey,
            $__custosWindowExtremumCount,
            $__custosWindowExtremumValues,
            $__custosWindowExtremumQueue,
            $__custosWindowExtremumHead,
            $__custosWindowExtremumTail,
            $__custosWindowExtremumResult,
            $__custosWindowExtremumIndex
        );
        $result = [];
        for ($i = 0; $i <= count($values) - $width; ++$i) {
            $result[] = min(array_slice($values, $i, $width));
        }

        return $result;
    }
    $__custosWindowExtremumCount = \count($values);
    if ($width > $__custosWindowExtremumCount) {
        return array();
    }
    foreach ($values as $__custosWindowExtremumKey => $__custosWindowExtremumValue) {
        if (
            !\is_int($__custosWindowExtremumValue)
            || \ReflectionReference::fromArrayElement($values, $__custosWindowExtremumKey) !== null
        ) {
            unset(
                $__custosWindowExtremumValue,
                $__custosWindowExtremumKey,
                $__custosWindowExtremumCount,
                $__custosWindowExtremumValues,
                $__custosWindowExtremumQueue,
                $__custosWindowExtremumHead,
                $__custosWindowExtremumTail,
                $__custosWindowExtremumResult,
                $__custosWindowExtremumIndex
            );
            $result = [];
            for ($i = 0; $i <= count($values) - $width; ++$i) {
                $result[] = min(array_slice($values, $i, $width));
            }

            return $result;
        }
    }
    $__custosWindowExtremumValues = \array_values($values);
    $__custosWindowExtremumQueue = array();
    $__custosWindowExtremumHead = 0;
    $__custosWindowExtremumTail = 0;
    $__custosWindowExtremumResult = array();
    for ($__custosWindowExtremumIndex = 0; $__custosWindowExtremumIndex < $__custosWindowExtremumCount; $__custosWindowExtremumIndex++) {
        while (
            $__custosWindowExtremumHead < $__custosWindowExtremumTail
            && $__custosWindowExtremumQueue[$__custosWindowExtremumHead] <= $__custosWindowExtremumIndex - $width
        ) {
            unset($__custosWindowExtremumQueue[$__custosWindowExtremumHead]);
            $__custosWindowExtremumHead++;
        }
        while (
            $__custosWindowExtremumHead < $__custosWindowExtremumTail
            && $__custosWindowExtremumValues[$__custosWindowExtremumQueue[$__custosWindowExtremumTail - 1]] >= $__custosWindowExtremumValues[$__custosWindowExtremumIndex]
        ) {
            $__custosWindowExtremumTail--;
            unset($__custosWindowExtremumQueue[$__custosWindowExtremumTail]);
        }
        $__custosWindowExtremumQueue[$__custosWindowExtremumTail] = $__custosWindowExtremumIndex;
        $__custosWindowExtremumTail++;
        if ($__custosWindowExtremumIndex >= $width - 1) {
            $__custosWindowExtremumResult[] = $__custosWindowExtremumValues[$__custosWindowExtremumQueue[$__custosWindowExtremumHead]];
        }
    }

    return $__custosWindowExtremumResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
