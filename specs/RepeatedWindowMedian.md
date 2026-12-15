---
id: RepeatedWindowMedian
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedWindowMedian

## Summary

Maintain rolling value frequencies instead of copying and sorting every overlapping window for its indexed middle value. Compressed ranks and a Fenwick frequency tree can replace O(n*w log w) repeated sorting with O(n log n) time and O(n) auxiliary space, excluding output.

## Detection

The complete function has an ordinary array parameter followed by an integer width parameter, with no references, defaults or variadics. Its only statements initialize a separate result array to empty, run the counted loop and return the result. The function does not return by reference.

The loop starts a separate counter at decimal integer zero, increments it by one and continues while it is less than or equal to the input array's global count minus the width. Its body has exactly three statements: assign the global array_slice of the input, counter and width to a separate window variable; globally sort or rsort that window with default flags; append the window's element at the global intdiv of its global count by decimal integer two.

Every call has exact positional arguments, with no names, references or unpacking. All five variable roles are distinct ordinary cells, not superglobals or the reserved this variable. Array offsets use square brackets.

## Exceptions (no report)

- E1. Other bodies, changed inputs, different boundaries, ranks, flags, arithmetic means, endpoint indexes, unresolved or shadowed builtins and additional effects are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire counted loop.
- Severity: warning.
- Message: `Maintain rolling middle ranks: O(n*w log w) repeated sorting can become O(n log n) time with O(n) auxiliary space.`

Here n is input cardinality and w is a positive window width. Integer comparisons and index arithmetic have constant modeled cost. Even windows retain the original sort direction's indexed middle value rather than averaging two values.

## Fix

No quick-fix.

When every value is a plain integer and the width is positive, the values can be sorted once and compressed into ranks; a Fenwick tree of rank counts then tracks the active window, adding the incoming value and removing the expired one, and binary lifting picks the middle occurrence (floor(w/2)+1 ascending, w-floor(w/2) descending) in O(log n) per window. Non-integer values, referenced cells and very small widths are better served by the original code. This is left to the developer because a safe automatic rewrite would add more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function middle_windows(array $values, int $width)
{
    $result = [];
    <warning descr="Maintain rolling middle ranks: O(n*w log w) repeated sorting can become O(n log n) time with O(n) auxiliary space.">for ($i = 0; $i <= count($values) - $width; ++$i) {
        $window = array_slice($values, $i, $width);
        sort($window);
        $result[] = $window[intdiv(count($window), 2)];
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
