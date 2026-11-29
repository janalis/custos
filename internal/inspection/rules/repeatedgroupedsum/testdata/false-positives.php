<?php
function looseSums(array $keys, array $rows) {
    $totals = [];
    foreach ($keys as $key) {
        $total = 0;
        foreach ($rows as $row) {
            if ($row['kind'] == $key) {
                $total += $row['amount'];
            }
        }
        $totals[$key] = $total;
    }
    return $totals;
}
function appendedSums(array $keys, array $rows) {
    $totals = [];
    foreach ($keys as $key) {
        $total = 0;
        foreach ($rows as $row) {
            if ($row['kind'] === $key) {
                $total += $row['amount'];
            }
        }
        $totals[] = $total;
    }
    return $totals;
}
