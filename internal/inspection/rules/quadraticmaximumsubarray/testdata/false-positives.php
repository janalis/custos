<?php
function nonemptySum(array $values) {
    $size = count($values);
    $best = $values[0];
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($sum > $best) {
                $best = $sum;
            }
        }
    }
    return $best;
}

function referenceInput(array &$values) {
    $size = count($values);
    $best = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($sum > $best) {
                $best = $sum;
            }
        }
    }
    return $best;
}
