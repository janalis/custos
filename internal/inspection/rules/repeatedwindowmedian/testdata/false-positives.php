<?php
function different_rank(array $values, int $width) {
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $window = array_slice($values, $i, $width);
        sort($window);
        $result[] = $window[intdiv(count($window), 3)];
    }
    return $result;
}
function incomplete_windows(array $values, int $width) {
    $result = [];
    for ($i = 0; $i < count($values) - $width; $i++) {
        $window = array_slice($values, $i, $width);
        sort($window);
        $result[] = $window[intdiv(count($window), 2)];
    }
    return $result;
}
