<?php
function looseCounts(array $keys, array $rows) {
    $counts = [];
    foreach ($keys as $key) {
        $count = 0;
        foreach ($rows as $row) {
            if ($row['kind'] == $key) {
                $count++;
            }
        }
        $counts[$key] = $count;
    }
    return $counts;
}
function appendedCounts(array $keys, array $rows) {
    $counts = [];
    foreach ($keys as $key) {
        $count = 0;
        foreach ($rows as $row) {
            if ($row['kind'] === $key) {
                $count++;
            }
        }
        $counts[] = $count;
    }
    return $counts;
}
