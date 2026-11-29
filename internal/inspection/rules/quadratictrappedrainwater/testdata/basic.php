<?php
function trappedWater(array $heights) {
    $size = count($heights);
    $water = 0;
    <warning descr="Track water boundaries with two pointers: quadratic maximum scans can become O(n) time with O(1) auxiliary space.">for ($i = 0; $i < $size; $i++) {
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
        $water += min($left, $right) - $heights[$i];
    }</warning>
    return $water;
}
