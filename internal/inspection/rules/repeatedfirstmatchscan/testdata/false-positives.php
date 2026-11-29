<?php
function looseFirstRows(array $keys, array $rows) {
    $result = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($row['group'] == $key) {
                $result[$key] = $row;
                break;
            }
        }
    }
    return $result;
}
function lastRows(array $keys, array $rows) {
    $result = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($row['group'] === $key) {
                $result[$key] = $row;
            }
        }
    }
    return $result;
}
