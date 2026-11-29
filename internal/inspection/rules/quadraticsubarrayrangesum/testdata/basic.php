<?php
function rangeSum(array $values) {
    $size = count($values);
    $total = 0;
    <warning descr="Sum maximum and minimum ownership spans: quadratic range-sum scans can become O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; $start++) {
        $minimum = PHP_INT_MAX;
        $maximum = 0;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total += $maximum - $minimum;
        }
    }</warning>
    return $total;
}
