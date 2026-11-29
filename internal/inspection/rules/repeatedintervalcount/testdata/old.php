<?php
function interval_counts(array $values, array $queries) {
    $result = [];
    <warning descr="Sort once for interval counts: O(n*q) repeated scans can become O((n+q) log n) time with O(n) auxiliary space.">foreach ($queries as $query) {
        $count = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $count++;
            }
        }
        $result[] = $count;
    }</warning>
    return $result;
}
