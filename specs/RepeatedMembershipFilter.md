---
id: RepeatedMembershipFilter
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedMembershipFilter

## Summary

Index membership once instead of scanning the right collection for every left value: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space.

## Detection

Recognize strict positional global membership filtering in a by-value foreach: a direct or negated membership condition appends the current element to a distinct output array. The haystack is a distinct local known to be an array whose visible loop uses do not modify it. Methods and closures, keys, additional loop statements, prologues, and suffixes are supported. Also recognize a direct `array_filter` call with a single-parameter arrow or single-return closure predicate consisting of strict membership or its negation. Needles may include expressions such as a method call on the callback argument.

## Exceptions (no report)

- E1. Exclude loose comparisons, custom functions, named or unpacked arguments, keyed output, reference iteration, visibly modified or aliased haystacks, and unrelated algorithms.
- E2. New region detection skips a haystack initialized by an immediately preceding literal array without unpacking: its search dimension is fixed by source size, so indexing does not establish an asymptotic gain.
- E3. The original complete-function recognizer is retained.

## Report

- Range: the recognized membership call or the original complete filtering loop.
- Severity: warning.
- Message: `Index membership once: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space; preserve left duplicates and first-to-last order.`

The dimensions n and m count left and right entries. Expected hash access assumes unit-cost scalar keys; hashing strings also depends on their length.

## Fix

None. A faster version can be written by hand: before the loop, flip the right-hand array into a lookup table keyed by its values, then test each left value with a key lookup instead of a strict search. This runs in expected O(n+m) time with O(m) extra memory, but it is only equivalent when both sides hold integers or strings, since other values cannot be keys and numeric strings would merge with integers unless the keys are tagged by type. Guarding those cases automatically would add more code than the filter it replaces, so the rewrite is left to the developer.

## Options

None.

## PHP versions

Reporting has no version restriction.

## Examples

```php
<?php

function matchingValues(array $left, array $right)
{
    $result = [];
    <warning descr="Index membership once: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space; preserve left duplicates and first-to-last order.">foreach ($left as $value) {
        if (in_array($value, $right, true)) {
            $result[] = $value;
        }
    }</warning>

    return $result;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
