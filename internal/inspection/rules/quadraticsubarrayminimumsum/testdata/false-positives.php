<?php
function differentMinimum(array $values) {
    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; $start++) {
        $minimum = PHP_INT_MAX;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            $total -= $minimum;
        }
    }
    return $total;
}
