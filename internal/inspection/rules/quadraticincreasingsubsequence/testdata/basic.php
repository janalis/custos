<?php
function increasingLength(array $values) {
    $size = count($values);
    $lengths = array_fill(0, $size, 1);
    $best = 0;
    <warning descr="Track minimal subsequence tails: quadratic increasing-subsequence length can become O(n log n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; $i++) {
        for ($j = 0; $j < $i; $j++) {
            if ($values[$j] < $values[$i] && $lengths[$j] + 1 > $lengths[$i]) {
                $lengths[$i] = $lengths[$j] + 1;
            }
        }
        if ($lengths[$i] > $best) {
            $best = $lengths[$i];
        }
    }</warning>
    return $best;
}
