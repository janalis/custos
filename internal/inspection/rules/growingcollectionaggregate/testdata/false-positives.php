<?php
function independent(array $items) {
    foreach ($items as $item) {
        if (is_int($item)) {
            $values = [$item];
            echo array_sum($values);
        }
    }
}
function nonIntegerElements(array $items) {
    $values = [];
    foreach ($items as $item) {
        if (is_string($item)) {
            $values[] = $item;
            echo array_sum($values);
        }
    }
}
function emptyMinimum(array $items) {
    $values = [];
    foreach ($items as $item) {
        if (is_int($item)) {
            echo min($values);
            $values[] = $item;
        }
    }
}
function boxedAggregate($values) {
    return array_sum([$values]);
}
function wrongAggregate(string $values) {
    return array_sum($values);
}
function invalidAggregateWrappers(array $items) {
    $values = [];
    foreach ($items as $item) {
        $values[] = 1;
        boxedAggregate($values);
        wrongAggregate($values);
    }
}
