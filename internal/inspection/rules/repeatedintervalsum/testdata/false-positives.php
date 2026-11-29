<?php
function openIntervals(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $sum = 0;
        foreach ($values as $value) {
            if ($value > $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
    }
    return $result;
}
function offsetSum(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $sum = 1;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
    }
    return $result;
}
