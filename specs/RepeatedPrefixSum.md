---
id: RepeatedPrefixSum
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# RepeatedPrefixSum

## Summary

Maintain a running total instead of repeatedly copying and summing longer prefixes. The recognized prefix-sum algorithm can improve from O(n²) to O(n) time with O(1) auxiliary space, excluding its output.

## Detection

The complete function has one ordinary array parameter, no reference parameters, and only an empty-result initialization, the counted loop and a return of that result. A counted loop starts its plain counter at one, increments it by one and continues while the counter is less than or equal to the ordinary count of an unchanged input array. Its only body statement appends the sum of a zero-offset slice of that input, whose length is the counter, to a separate result array. All builtin calls resolve to their global definitions, with positional arguments, no unpacking and no reference arguments. The result array is initialized to an empty array immediately before the loop. The counter, input and result variables are distinct.

## Exceptions (no report)

Different loop boundaries, slice offsets, array-slice flags, named arguments, reference assignments, conditional loops and changed inputs are excluded. A high complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire counted loop.
- Severity: warning.
- Message: `Maintain a running prefix total: O(n²) repeated slicing and summing can become O(n) time with O(1) auxiliary space.`

Here n is the input array cardinality. Scalar integer addition has constant modeled cost.

## Fix

Offer an explicitly risky whole-function rewrite only when the complete function has one ordinary, nonreference array parameter and exactly the empty-result initialization, recognized loop and return of that result. Require distinct parameter, counter and result variables, with no comments, superglobals or ticks.

The rewrite traverses the input in insertion order, adding each nonnegative integer to a running integer total and appending that total to a fresh result array. It checks the remaining integer range before every addition. Negative integers, nonintegers and a possible overflow take the original algorithm unchanged; release all generated temporary values before entering that fallback. Preserve the empty-input result and include the final full-array sum. Input keys do not appear in the appended result, matching the original slice-and-sum algorithm.

The quick-fix requires risky-fix opt-in because it changes evaluation timing and allocation behavior. It does not reassociate floating-point arithmetic or change overflow behavior.

## Options

None.

## PHP versions

No gating.

## Examples

```php
<?php

function totals(array $values)
{
    $result = [];
    <warning descr="Maintain a running prefix total: O(n²) repeated slicing and summing can become O(n) time with O(1) auxiliary space.">for ($i = 1; $i <= count($values); ++$i) {
        $result[] = array_sum(array_slice($values, 0, $i));
    }</warning>

    return $result;
}
```

```php
<?php

function totals(array $values)
{
    $__custosPrefixTotal = 0;
    $__custosPrefixResult = array();
    foreach ($values as $__custosPrefixValue) {
        if (
            !\is_int($__custosPrefixValue)
            || $__custosPrefixValue < 0
            || $__custosPrefixValue > \PHP_INT_MAX - $__custosPrefixTotal
        ) {
            unset($__custosPrefixValue, $__custosPrefixResult, $__custosPrefixTotal);
            $result = [];
            for ($i = 1; $i <= count($values); ++$i) {
                $result[] = array_sum(array_slice($values, 0, $i));
            }

            return $result;
        }
        $__custosPrefixTotal += $__custosPrefixValue;
        $__custosPrefixResult[] = $__custosPrefixTotal;
    }

    return $__custosPrefixResult;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
