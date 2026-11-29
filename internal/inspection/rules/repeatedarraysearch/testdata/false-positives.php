<?php
function loosePositions(array $needles, array $haystack) {
    $positions = [];
    foreach ($needles as $needle) {
        $positions[] = array_search($needle, $haystack);
    }
    return $positions;
}
function replacedPositions(array $needles, array $haystack) {
    $positions = [];
    foreach ($needles as $needle) {
        $positions = array_search($needle, $haystack, true);
    }
    return $positions;
}
