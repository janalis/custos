<?php
function minima(array $values, array $queries) {
    $result = [];
    <warning descr="Index repeated range extrema: O(n*q) slicing and scanning can become O(n+q log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $result[] = min(array_slice($values, $query[0], $query[1]));
    }</warning>
    return $result;
}
