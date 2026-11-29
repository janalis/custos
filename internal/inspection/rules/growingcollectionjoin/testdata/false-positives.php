<?php
function independent(array $items) {
    foreach ($items as $item) {
        if (is_string($item)) {
            $values = [$item];
            echo implode(',', $values);
        }
    }
}
function nonStringElements(array $items) {
    $values = [];
    foreach ($items as $item) {
        if (is_int($item)) {
            $values[] = $item;
            echo implode(',', $values);
        }
    }
}
function changingSeparator(array $items) {
    $separator = ',';
    $values = [];
    foreach ($items as $item) {
        if (is_string($item)) {
            $values[] = $item;
            echo implode($separator, $values);
            $separator .= ':';
        }
    }
}
function boxedJoin($values) {
    return implode(',', [$values]);
}
function wrongJoin(string $values) {
    return implode(',', $values);
}
function invalidJoinWrappers(array $items) {
    $values = [];
    foreach ($items as $item) {
        $values[] = 'text';
        boxedJoin($values);
        wrongJoin($values);
    }
}
