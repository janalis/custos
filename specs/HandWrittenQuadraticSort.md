---
id: HandWrittenQuadraticSort
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# HandWrittenQuadraticSort

## Summary

Replace an adjacent-swap quadratic sort with a builtin sort when the input is an integer list.

## Detection

A named function with one nonreference array parameter contains exactly a global count assignment using one ordinary positional argument, a pair of canonical adjacent-swap for loops, and a return of the parameter. Both counters initialize to zero and increment by one. The outer counter is less than the count or count minus one. The inner counter is less than count minus one, optionally subtracting the outer counter first. The inner body only compares adjacent elements at the inner counter and that counter plus one, then uses exactly three plain assignments through a temporary variable to swap those elements. A greater-than comparison sorts ascending; a less-than comparison sorts descending. Array, count, counters and temporary names must all differ.

## Exceptions (no report)

Reference returns, reference or variadic parameters, default arguments, superglobals, comments within the function body, ticks, alternate loop bounds, additional statements, alternative branches, nonadjacent comparisons and swaps with observable side effects are excluded. The finding identifies this concrete bubble-sort shape rather than treating every nested loop as an inefficient sort.

## Report

- Range: the outer loop.
- Severity: warning.
- Message: `Replace the adjacent-swap sort: O(n²) comparisons can become expected O(n*log(n)) for an integer list.`

Here n is the array length. Element comparisons are constant-time for the supported integer fast path.

## Fix

On PHP 8.0 or later, offer an explicitly risky whole-function rewrite. Validate that the input has consecutive integer keys starting at zero, integer values and no referenced elements. Use the native ascending or descending value sort on the validated input, then return it. Use fully qualified builtin functions and class names so namespace shadowing cannot redirect validation or sorting. Unsupported inputs execute the original function body after all generated temporary references have been released. The rewrite preserves strict integer ordering and return values; auxiliary storage and eager input inspection require risky-fix opt-in. No fix is offered on earlier PHP versions.

## Options

None.

## PHP versions

The diagnostic has no version gating. The quick-fix requires PHP 8.0 or later.

## Examples

```php
<?php

function ordered(array $items)
{
    $n = count($items);
    <warning descr="Replace the adjacent-swap sort: O(n²) comparisons can become expected O(n*log(n)) for an integer list.">for ($i = 0; $i < $n; ++$i) {
        for ($j = 0; $j < $n - $i - 1; ++$j) {
            if ($items[$j] > $items[$j + 1]) {
                $saved = $items[$j];
                $items[$j] = $items[$j + 1];
                $items[$j + 1] = $saved;
            }
        }
    }</warning>

    return $items;
}
```

```php
<?php

function ordered(array $items)
{
    $__custosBubbleExpected = 0;
    foreach ($items as $__custosBubbleKey => $__custosBubbleValue) {
        if (
            $__custosBubbleKey !== $__custosBubbleExpected
            || !\is_int($__custosBubbleValue)
            || \ReflectionReference::fromArrayElement($items, $__custosBubbleKey) !== null
        ) {
            unset($__custosBubbleExpected, $__custosBubbleKey, $__custosBubbleValue);
            $n = count($items);
            for ($i = 0; $i < $n; ++$i) {
                for ($j = 0; $j < $n - $i - 1; ++$j) {
                    if ($items[$j] > $items[$j + 1]) {
                        $saved = $items[$j];
                        $items[$j] = $items[$j + 1];
                        $items[$j + 1] = $saved;
                    }
                }
            }

            return $items;
        }
        ++$__custosBubbleExpected;
    }
    unset($__custosBubbleKey, $__custosBubbleValue, $__custosBubbleExpected);
    \sort($items, \SORT_REGULAR);

    return $items;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
