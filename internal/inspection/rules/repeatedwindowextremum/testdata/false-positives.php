<?php
function excludes_final_window(array $values, int $width) {
    $result = [];
    for ($i = 0; $i < count($values) - $width; $i++) {
        $result[] = min(array_slice($values, $i, $width));
    }
    return $result;
}
function different_width(array $values, int $width) {
    $result = [];
    for ($i = 0; $i <= count($values) - $width; $i++) {
        $result[] = min(array_slice($values, $i, 1));
    }
    return $result;
}
