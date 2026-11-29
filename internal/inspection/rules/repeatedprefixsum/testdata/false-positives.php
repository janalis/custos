<?php
function excludes_full_sum(array $xs) {
    $out = [];
    for ($i = 1; $i < count($xs); $i++) {
        $out[] = array_sum(array_slice($xs, 0, $i));
    }
    return $out;
}
function nonzero_offset(array $xs) {
    $out = [];
    for ($i = 1; $i <= count($xs); $i++) {
        $out[] = array_sum(array_slice($xs, 1, $i));
    }
    return $out;
}
