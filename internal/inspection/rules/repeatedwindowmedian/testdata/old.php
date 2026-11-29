<?php
function middle_windows(array $values, int $width) {
    $result = [];
    <warning descr="Maintain rolling middle ranks: O(n*w log w) repeated sorting can become O(n log n) time with O(n) auxiliary space.">for ($i = 0; $i <= count($values) - $width; $i++) {
        $window = array_slice($values, $i, $width);
        sort($window);
        $result[] = $window[intdiv(count($window), 2)];
    }</warning>
    return $result;
}
