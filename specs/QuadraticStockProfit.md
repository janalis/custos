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

Count resolves to the global builtin with one ordinary positional argument. All roles use distinct ordinary locals. References, defaults, variadics, extra statements, alternate comparisons or loop bounds, comments and dynamic bindings are excluded. Closures with reference captures or captured algorithm locals are excluded. Reference-returning callables, ticks and files containing an explicit `__LINE__` constant are excluded.

The best-profit update may instead assign resolved global `max(current best, current profit)` in that exact argument order. The separate profit assignment must remain immediately before this update. Require exactly two ordinary positional arguments, no unpacking or reference arguments, and the same target and profit locals. Preserve the existing whole-body and role requirements.

## Report

- Range: the outer for statement.
- Severity: warning.
- Message: `Track the cheapest earlier price: quadratic stock-profit scans can become O(n) time with O(1) auxiliary space.`

## Fix

Offer a risky minimum-price optimization on PHP 8.0 or later. Validate the full input as a nonreference list of nonnegative native integers. This makes every price difference representable as an integer. Track the smallest price and the greatest difference from it while visiting each price once. Preserve zero profit for empty, singleton, equal-price and decreasing-price inputs, including the original allowance of making no trade.

Unsupported inputs execute the original body after all generated temporaries have been cleared, preserving arithmetic, errors, object lifetimes, keys and input pointers. Earlier inspection requires risky opt-in. Fresh names avoid source locals and nested captures. Clear temporaries before returning.

## Options

None.

## PHP versions

PHP 8.0 and later.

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

```php
<?php

function stockProfit(array $prices)
{
    $__custosStock43_0Ordinal = 0;
    $__custosStock43_0Ok = true;
    foreach ($prices as $__custosStock43_0Key => $__custosStock43_0Value) {
        if (
            $__custosStock43_0Key !== $__custosStock43_0Ordinal
            || !\is_int($__custosStock43_0Value)
            || $__custosStock43_0Value < 0
            || \ReflectionReference::fromArrayElement($prices, $__custosStock43_0Key) !== null
        ) {
            $__custosStock43_0Ok = false;
            break;
        }
        $__custosStock43_0Ordinal++;
    }
    unset($__custosStock43_0Key, $__custosStock43_0Value);
    if ($__custosStock43_0Ok) {
        $__custosStock43_0Minimum = \PHP_INT_MAX;
        $best = 0;
        foreach ($prices as $__custosStock43_0Value) {
            if ($__custosStock43_0Value < $__custosStock43_0Minimum) {
                $__custosStock43_0Minimum = $__custosStock43_0Value;
            }
            $__custosStock43_0Profit = $__custosStock43_0Value - $__custosStock43_0Minimum;
            if ($__custosStock43_0Profit > $best) {
                $best = $__custosStock43_0Profit;
            }
        }
        unset(
            $__custosStock43_0Ordinal,
            $__custosStock43_0Key,
            $__custosStock43_0Value,
            $__custosStock43_0Ok,
            $__custosStock43_0Minimum,
            $__custosStock43_0Profit
        );

        return $best;
    }
    unset(
        $__custosStock43_0Ordinal,
        $__custosStock43_0Key,
        $__custosStock43_0Value,
        $__custosStock43_0Ok,
        $__custosStock43_0Minimum,
        $__custosStock43_0Profit
    );

    $size = count($prices);
    $best = 0;
    for ($buy = 0; $buy < $size; ++$buy) {
        for ($sell = $buy + 1; $sell < $size; ++$sell) {
            $profit = $prices[$sell] - $prices[$buy];
            if ($profit > $best) {
                $best = $profit;
            }
        }
    }

    return $best;
}
```

## Divergences

Native custos inspection; no EA counterpart or conformance requirement.
