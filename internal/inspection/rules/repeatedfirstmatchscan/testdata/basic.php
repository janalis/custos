<?php
function firstRows(array $keys, array $rows) {
    $result = [];
    <warning descr="Index first matching rows: repeated scans can become expected O(n+m) lookups.">foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($row['group'] === $key) {
                $result[$key] = $row;
                break;
            }
        }
    }</warning>
    return $result;
}
