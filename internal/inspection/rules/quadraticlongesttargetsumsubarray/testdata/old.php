<?php
function longestTargetSum(array $values, int $target) {
    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if ($sum === $target && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }
    return $best;
}
