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

Other bodies, changed inputs, different boundaries, ranks, flags, arithmetic means, endpoint indexes, unresolved or shadowed builtins and additional effects are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire counted loop.
- Severity: warning.
- Message: `Maintain rolling middle ranks: O(n*w log w) repeated sorting can become O(n log n) time with O(n) auxiliary space.`

Here n is input cardinality and w is a positive window width. Integer comparisons and index arithmetic have constant modeled cost. Even windows retain the original sort direction's indexed middle value rather than averaging two values.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. A positive oversized width returns an empty result. Nonpositive widths, inputs at the platform's maximum integer cardinality and widths smaller than ceil(log2(n+1)) use the original body. Calculate that threshold with integer arithmetic rather than floating-point logarithms or n+1 addition.

Otherwise require integer values with no referenced cells, checking references with the builtin reflection facility. Normalize values into insertion order, sort a private copy and compress distinct values into ascending ranks. Find each normalized value's rank with binary search, retaining duplicate multiplicities without relying on arbitrary-value hash keys.

Maintain the active window's rank frequencies in a Fenwick tree. Add each incoming rank, remove the expired rank, and use binary lifting to select the requested occurrence after each complete window. Ascending windows select occurrence floor(w/2)+1; descending windows select occurrence w-floor(w/2). Include the first and final full windows. Preserve arbitrary input keys, duplicate values and both integer extremes.

Bound storage and all indexes by actual input size. Guard the extra frequency slot, power-of-two doubling, low-bit updates and binary-lifting additions before performing arithmetic that could leave the index range. Release discarded sorting and normalization storage when it is no longer needed.

Unsupported values and referenced cells run the original body after releasing generated temporaries. Preserve original errors, warnings, coercions, negative slicing behavior, empty-window behavior and object destruction order. Generated locals do not collide with the original function. Additional storage and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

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
