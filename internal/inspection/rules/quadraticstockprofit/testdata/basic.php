<?php
function stockProfit(array $prices) {
    $size = count($prices);
    $best = 0;
    <warning descr="Track the cheapest earlier price: quadratic stock-profit scans can become O(n) time with O(1) auxiliary space.">for ($buy = 0; $buy < $size; $buy++) {
        for ($sell = $buy + 1; $sell < $size; $sell++) {
            $profit = $prices[$sell] - $prices[$buy];
            if ($profit > $best) {
                $best = $profit;
            }
        }
    }</warning>
    return $best;
}
