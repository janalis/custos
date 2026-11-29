<?php
function shiftedFromBothEnds(array $items) {
    $result = [];
    while (!empty($items)) {
        $result[] = array_shift($items);
        array_pop($items);
    }
    return $result;
}
function preservesNamedCallFailure(array $items) {
    $result = [];
    while (!empty($items)) {
        $result[] = array_shift(wrong: $items);
    }
    return $result;
}
function partialDrain(array $items) {
    $result = [];
    while (count($items) > 1) {
        $result[] = array_shift($items);
    }
    return $result;
}
