<?php
function reversed_endpoints(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $result[] = array_sum(array_slice($values, $query[1], $query[0]));
    }
    return $result;
}
function observes_query(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        echo $query[0];
        $result[] = array_sum(array_slice($values, $query[0], $query[1]));
    }
    return $result;
}
