<?php
function excludes_final_window(array $values, int $width) {
    $result = [];
    for ($i = 0; $i < count($values) - $width; $i++) {
        $result[] = array_sum(array_slice($values, $i, $width));
    }
    return $result;
}
function skipped_first_window(array $values, int $width) {
    $result = [];
    for ($i = 1; $i <= count($values) - $width; $i++) {
        $result[] = array_sum(array_slice($values, $i, $width));
    }
    return $result;
}
