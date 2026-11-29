<?php
function looseOrder(array $items) {
    $copy = $items;
    sort($copy);
    return $copy == $items;
}
function explicitComparatorMode(array $items) {
    $copy = $items;
    sort($copy, SORT_NUMERIC);
    return $copy === $items;
}
function invalidNamedBinding(array $items) {
    $copy = $items;
    sort(wrong: $copy);
    return $copy === $items;
}
