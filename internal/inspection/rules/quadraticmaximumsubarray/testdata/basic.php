<?php
function maximumSum(array $values) {
    $size = count($values);
    $best = 0;
    <warning descr="Keep a running maximum-subarray sum: quadratic scans can become O(n) time with O(1) auxiliary space.">for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($sum > $best) {
                $best = $sum;
            }
        }
    }</warning>
    return $best;
}
