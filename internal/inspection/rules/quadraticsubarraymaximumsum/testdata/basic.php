<?php
function maximumSum(array $values) {
    $size = count($values);
    $total = 0;
    <warning descr="Assign maximum ownership spans with a monotonic stack: quadratic interval scans can become O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; $start++) {
        $maximum = 0;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total += $maximum;
        }
    }</warning>
    return $total;
}
