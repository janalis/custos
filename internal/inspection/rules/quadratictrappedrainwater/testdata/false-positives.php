<?php
function differentWater(array $heights) {
    $size = count($heights);
    $water = 0;
    for ($i = 0; $i < $size; $i++) {
        $left = 0;
        for ($j = 0; $j <= $i; $j++) {
            if ($heights[$j] > $left) {
                $left = $heights[$j];
            }
        }
        $right = 0;
        for ($j = $i; $j < $size; $j++) {
            if ($heights[$j] > $right) {
                $right = $heights[$j];
            }
        }
        $water += max($left, $right) - $heights[$i];
    }
    return $water;
}
