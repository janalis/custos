<?php
function inclusiveRanks(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $rank = 0;
        foreach ($values as $value) {
            if ($value <= $query) {
                $rank++;
            }
        }
        $result[] = $rank;
    }
    return $result;
}
function keyedRanks(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $rank = 0;
        foreach ($values as $value) {
            if ($value < $query) {
                $rank++;
            }
        }
        $result[$query] = $rank;
    }
    return $result;
}
