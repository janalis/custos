<?php
function countSums(array $values, int $target) {
    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($sum === $target) {
                $answer++;
            }
        }
    }
    return $answer;
}
