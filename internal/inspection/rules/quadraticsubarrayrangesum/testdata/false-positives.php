<?php
function differentRange(array $values) {
    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; $start++) {
        $minimum = PHP_INT_MAX;
        $maximum = 0;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total -= $maximum - $minimum;
        }
    }
    return $total;
}
