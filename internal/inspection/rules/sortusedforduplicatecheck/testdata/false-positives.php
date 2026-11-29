<?php
function looseDuplicates(array $items) {
    sort($items);
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i] == $items[$i - 1]) {
            return true;
        }
    }
    return false;
}
function alternateCountBinding(array $items) {
    sort($items);
    for ($i = 1; $i < count(wrong: $items); $i++) {
        if ($items[$i] === $items[$i - 1]) {
            return true;
        }
    }
    return false;
}
function extraSortFlag(array $items) {
    sort($items, SORT_NUMERIC);
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i] === $items[$i - 1]) {
            return true;
        }
    }
    return false;
}
