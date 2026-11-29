<?php
function exclusive_upper(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $count = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value < $query[1]) {
                $count++;
            }
        }
        $result[] = $count;
    }
    return $result;
}
function observable_value(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $count = 0;
        foreach ($values as $value) {
            echo $value;
            if ($value >= $query[0] && $value <= $query[1]) {
                $count++;
            }
        }
        $result[] = $count;
    }
    return $result;
}
