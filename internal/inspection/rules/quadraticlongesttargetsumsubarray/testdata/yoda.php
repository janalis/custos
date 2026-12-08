<?php
function longestTargetSum(array $values, int $target) {
    $size = count($values);
    $best = 0;
    <warning descr="Retain earliest prefix positions: quadratic target-sum interval scans can become expected O(n) time with O(n) auxiliary space.">for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if ($target === $sum && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }</warning>
    return $best;
}

function looseTargetSum(array $values, int $target) {
    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if ($target == $sum && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }
    return $best;
}

function bestTargetSum(array $values, int $target) {
    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if ($target === $best && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }
    return $best;
}
