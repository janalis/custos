<?php
function looseCartesianPairs(array $left, array $right) {
    $total = 0;
    foreach ($left as $a) {
        foreach ($right as $b) {
            if ($a == $b) {
                $total++;
            }
        }
    }
    return $total;
}
function doubledCartesianPairs(array $left, array $right) {
    $total = 0;
    foreach ($left as $a) {
        foreach ($right as $b) {
            if ($a === $b) {
                $total += 2;
            }
        }
    }
    return $total;
}
