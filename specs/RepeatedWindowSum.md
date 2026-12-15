---
id: RepeatedWindowSum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedWindowSum

## Summary

Maintain a rolling window total instead of copying and summing overlapping slices. For positive window widths, O(n*w) repeated work can become O(n) time with O(n) auxiliary space for normalized input values.

## Detection

The complete function has an ordinary array parameter followed by an integer width parameter, with no references, defaults or variadics. Its only statements initialize a distinct result variable to an empty array, run the counted loop and return the result.

The loop initializes a distinct counter to zero, increments it by one and continues while it is less than or equal to the input array's global count minus the width. Its only body statement appends the global sum of a global array slice whose input, offset and length are respectively the input array, counter and width. All calls use exact positional arguments, with no reference arguments or unpacking. The function does not return by reference or use superglobal variable cells.

## Exceptions (no report)

- E1. Changed inputs, different boundaries, flags, named arguments, unresolved builtins, other function bodies and aliased variable roles are excluded.
- E2. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire counted loop.
- Severity: warning.
- Message: `Maintain a rolling window total: O(n*w) repeated slicing and summing can become O(n) time with O(n) auxiliary space.`

Here n is the input cardinality and w is a positive window width. Integer addition and subtraction have constant modeled cost. Auxiliary space excludes output.

## Fix

No quick-fix. For a positive width and nonnegative integer values held without references whose total fits the integer range, copy the values into a list, sum the first full window, then slide it by subtracting the value that leaves and adding the value that enters, appending each total. This takes O(n) time and O(n) extra memory for the list. The rewrite is left to the developer because a safe automatic version would have to validate the width and every value and keep the original loop as a fallback, adding more code than it removes.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function windows(array $values, int $width)
{
    $result = [];
    <warning descr="Maintain a rolling window total: O(n*w) repeated slicing and summing can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i <= count($values) - $width; ++$i) {
        $result[] = array_sum(array_slice($values, $i, $width));
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
