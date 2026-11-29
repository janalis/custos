<?php
function countSums(array $values, int $target) {
    $size = count($values);
    $answer = 0;
    <warning descr="Count matching prefix sums: quadratic subarray-sum scans can become expected O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($sum === $target) {
                $answer++;
            }
        }
    }</warning>
    return $answer;
}
