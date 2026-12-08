<?php
function firstRowsMirrored(array $keys, array $rows) {
    $result = [];
    <warning descr="Index first matching rows: repeated scans can become expected O(n+m) lookups.">foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($key === $row['group']) {
                $result[$key] = $row;
                break;
            }
        }
    }</warning>
    return $result;
}
function firstRowsLoose(array $keys, array $rows) {
    $result = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($key == $row['group']) {
                $result[$key] = $row;
                break;
            }
        }
    }
    return $result;
}
