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

- E1. Changed inputs, different boundaries, flags, named arguments, unresolved builtins, different function bodies and aliased variable roles are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire counted loop.
- Severity: warning.
- Message: `Maintain a monotonic window queue: O(n*w) repeated slicing and extremum scans can become amortized O(n) time with O(n) auxiliary space.`

Here n is the input cardinality and w is a positive window width. Integer comparisons have constant modeled cost. Auxiliary space excludes output.

## Fix

No quick-fix. For integer values and a positive width, a hand-written version keeps a queue of candidate positions whose values stay monotonic: positions that left the window are dropped from the front, dominated candidates are dropped from the back before the current position is appended, and the front value is emitted once the first window is complete. Every position enters and leaves the queue once, for amortized O(n) time with O(n) extra memory. It is left to the developer because a safe automatic rewrite, which must validate the input and keep the original loop for other values and widths, would add more code than it removes.

## Options

None.

## PHP versions

No version restriction.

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

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
