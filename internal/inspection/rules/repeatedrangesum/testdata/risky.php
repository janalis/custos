<?php
function totals(array $values, array $queries) {
    $result = [];
    <warning descr="Precompute range totals: O(n*q) repeated slicing and summing can become O(n+q) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $result[] = array_sum(array_slice($values, $query[0], $query[1]));
    }</warning>
    return $result;
}
