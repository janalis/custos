<?php
function independent(array $items) {
    foreach ($items as $item) {
        if (is_string($item)) {
            $values = [$item];
            echo count(array_unique($values));
        }
    }
}
function nonStringElements(array $items) {
    $values = [];
    foreach ($items as $item) {
        if (is_int($item)) {
            $values[] = $item;
            echo count(array_unique($values));
        }
    }
}
function writeBack(array $items) {
    $values = [];
    foreach ($items as $item) {
        if (is_string($item)) {
            $values[] = $item;
            $values = array_unique($values);
        }
    }
}
function boxedDeduplication($values) {
    return array_unique([$values]);
}
function wrongDeduplication(int $values) {
    return array_unique($values);
}
function invalidDeduplicationWrappers(array $items) {
    $values = [];
    foreach ($items as $item) {
        $values[] = 'text';
        boxedDeduplication($values);
        wrongDeduplication($values);
    }
}
