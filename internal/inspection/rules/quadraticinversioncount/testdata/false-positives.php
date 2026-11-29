<?php
function includes_duplicates(array $values) {
    $total = 0;
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($values[$i] >= $values[$j]) {
                $total++;
            }
        }
    }
    return $total;
}
function includes_same_position(array $values) {
    $total = 0;
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i; $j < $n; $j++) {
            if ($values[$i] > $values[$j]) {
                $total++;
            }
        }
    }
    return $total;
}
