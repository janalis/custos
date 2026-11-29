<?php
function stockProfit(array $prices) {
$__custosStock42_0Ordinal = 0;$__custosStock42_0Ok = true;
foreach ($prices as $__custosStock42_0Key => $__custosStock42_0Value) {
if ($__custosStock42_0Key !== $__custosStock42_0Ordinal || !\is_int($__custosStock42_0Value) || $__custosStock42_0Value < 0 || \ReflectionReference::fromArrayElement($prices, $__custosStock42_0Key) !== null) {$__custosStock42_0Ok = false;break;}$__custosStock42_0Ordinal++;
}
unset($__custosStock42_0Key,$__custosStock42_0Value);
if ($__custosStock42_0Ok) {
$__custosStock42_0Minimum = \PHP_INT_MAX;$best = 0;
foreach ($prices as $__custosStock42_0Value) {
if ($__custosStock42_0Value < $__custosStock42_0Minimum) {$__custosStock42_0Minimum = $__custosStock42_0Value;}
$__custosStock42_0Profit = $__custosStock42_0Value - $__custosStock42_0Minimum;if ($__custosStock42_0Profit > $best) {$best = $__custosStock42_0Profit;}
}
unset($__custosStock42_0Ordinal, $__custosStock42_0Key, $__custosStock42_0Value, $__custosStock42_0Ok, $__custosStock42_0Minimum, $__custosStock42_0Profit);
return $best;
}
unset($__custosStock42_0Ordinal, $__custosStock42_0Key, $__custosStock42_0Value, $__custosStock42_0Ok, $__custosStock42_0Minimum, $__custosStock42_0Profit);

    $size = count($prices);
    $best = 0;
    for ($buy = 0; $buy < $size; $buy++) {
        for ($sell = $buy + 1; $sell < $size; $sell++) {
            $profit = $prices[$sell] - $prices[$buy];
            if ($profit > $best) {
                $best = $profit;
            }
        }
    }
    return $best;

}
