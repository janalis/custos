<?php
function loosePairs(array $values) {
    $total = 0;
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($values[$i] == $values[$j]) {
                $total++;
            }
        }
    }
    return $total;
}
function orderedPairs(array $values) {
    $total = 0;
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = 0; $j < $n; $j++) {
            if ($values[$i] === $values[$j]) {
                $total++;
            }
        }
    }
    return $total;
}
