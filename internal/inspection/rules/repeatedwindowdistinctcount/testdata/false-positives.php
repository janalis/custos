<?php
function explicitComparisonMode(array $items, int $width) {
    $result = [];
    for ($i = 0; $i <= count($items) - $width; $i++) {
        $result[] = count(array_unique(array_slice($items, $i, $width), SORT_NUMERIC));
    }
    return $result;
}
function differentSliceWidth(array $items, int $width) {
    $result = [];
    for ($i = 0; $i <= count($items) - $width; $i++) {
        $result[] = count(array_unique(array_slice($items, $i, 2)));
    }
    return $result;
}
function namedSliceBinding(array $items, int $width) {
    $result = [];
    for ($i = 0; $i <= count($items) - $width; $i++) {
        $result[] = count(array_unique(array_slice(array: $items, offset: $i, length: $width)));
    }
    return $result;
}
