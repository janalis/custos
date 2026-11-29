<?php
function looseExtrema(array $keys, array $rows) {
    $result = [];
    foreach ($keys as $key) {
        $matches = [];
        foreach ($rows as $row) {
            if ($row['kind'] == $key) {
                $matches[] = $row['amount'];
            }
        }
        $result[$key] = min($matches);
    }
    return $result;
}
function appendedExtrema(array $keys, array $rows) {
    $result = [];
    foreach ($keys as $key) {
        $matches = [];
        foreach ($rows as $row) {
            if ($row['kind'] === $key) {
                $matches[] = $row['amount'];
            }
        }
        $result[] = min($matches);
    }
    return $result;
}
