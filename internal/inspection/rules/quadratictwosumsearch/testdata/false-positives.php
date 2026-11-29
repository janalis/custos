<?php
function loose_sum(array $values, int $target) {
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($values[$i] + $values[$j] == $target) {
                return true;
            }
        }
    }
    return false;
}
function includes_same_position(array $values, int $target) {
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i; $j < $n; $j++) {
            if ($values[$i] + $values[$j] === $target) {
                return true;
            }
        }
    }
    return false;
}
