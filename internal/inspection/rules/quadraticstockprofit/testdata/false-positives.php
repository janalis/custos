<?php
function differentProfit(array $prices) {
    $size = count($prices);
    $best = 0;
    for ($buy = 0; $buy < $size; $buy++) {
        for ($sell = $buy + 1; $sell < $size; $sell++) {
            $profit = $prices[$buy] - $prices[$sell];
            if ($profit > $best) {
                $best = $profit;
            }
        }
    }
    return $best;
}
