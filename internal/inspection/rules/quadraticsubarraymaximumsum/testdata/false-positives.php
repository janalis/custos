<?php
function differentMaximum(array $values) {
    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; $start++) {
        $maximum = 0;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total -= $maximum;
        }
    }
    return $total;
}
