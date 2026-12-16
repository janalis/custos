---
id: QuadraticStockProfit
group: Complexity
kind: semantic
needs: [names]
php: { min: "8.0", max: "" }
---

# QuadraticStockProfit

## Summary

Replace repeated buy-and-later-sell comparisons with the smallest price seen so far.

## Detection

A function, method or block closure takes one ordinary array parameter. Its complete body caches count(prices), initializes the best profit to zero, and visits each buying index in an outer counted loop. An inner loop starts at the following index and visits later selling indices. It assigns selling price minus buying price to a profit local and updates the best when that profit is greater. The callable returns the best profit.

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals.

The best-profit update may instead assign resolved global `max(current best, current profit)` in that exact argument order. The separate profit assignment must remain immediately before this update. Require exactly two ordinary positional arguments, no unpacking or reference arguments, and the same target and profit locals. Preserve the existing whole-body and role requirements.

## Exceptions (no report)

- E1. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded.
- E2. Closures with reference captures or captured algorithm locals are excluded.
- E3. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Track the cheapest earlier price: quadratic stock-profit scans can become O(n) time with O(1) auxiliary space.`

## Fix

None. When the prices form a list of plain nonnegative integers without references, a single pass can keep the lowest price seen so far and the best difference between the current price and that minimum, which takes linear time and constant extra memory. That rewrite is left to the developer: a safe automatic version would have to validate the input and keep the original loops as a fallback for every other input, adding more code than it removes.

## Options

None.

## PHP versions

Requires PHP 8.0 or later.

## Examples

```php
<?php

function stockProfit(array $prices)
{
    $size = count($prices);
    $best = 0;
    <warning descr="Track the cheapest earlier price: quadratic stock-profit scans can become O(n) time with O(1) auxiliary space.">for ($buy = 0; $buy < $size; ++$buy) {
        for ($sell = $buy + 1; $sell < $size; ++$sell) {
            $profit = $prices[$sell] - $prices[$buy];
            if ($profit > $best) {
                $best = $profit;
            }
        }
    }</warning>

    return $best;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
