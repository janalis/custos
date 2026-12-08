<?php
function countXors(array $values, int $target) {
    $size = count($values);
    $answer = 0;
    <warning descr="Count matching prefix XORs: quadratic subarray scans can become expected O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum ^= $values[$j];
            if ($target === $sum) {
                $answer++;
            }
        }
    }</warning>
    return $answer;
}

function looseCount(array $values, int $target) {
    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum ^= $values[$j];
            if ($target == $sum) {
                $answer++;
            }
        }
    }
    return $answer;
}

function answerCount(array $values, int $target) {
    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum ^= $values[$j];
            if ($target === $answer) {
                $answer++;
            }
        }
    }
    return $answer;
}
