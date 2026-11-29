<?php
function numericDistinctRanges(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $result[] = count(array_unique(array_slice($values, $query[0], $query[1]), SORT_NUMERIC));
    }
    return $result;
}
