<?php
function differentArea(array $heights) {
    $size = count($heights);
    $best = 0;
    for ($i = 0; $i < $size; $i++) {
        $minimum = PHP_INT_MAX;
        for ($j = $i; $j < $size; $j++) {
            if ($heights[$j] < $minimum) {
                $minimum = $heights[$j];
            }
            $area = $minimum * ($j - $i);
            if ($area > $best) {
                $best = $area;
            }
        }
    }
    return $best;
}
