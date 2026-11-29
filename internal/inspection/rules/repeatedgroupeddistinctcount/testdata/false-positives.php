<?php
function looseDistinct(array $keys, array $rows) {
    $result = [];
    foreach ($keys as $key) {
        $unique = [];
        foreach ($rows as $row) {
            if ($row['kind'] == $key && !in_array($row['value'], $unique, true)) {
                $unique[] = $row['value'];
            }
        }
        $result[$key] = count($unique);
    }
    return $result;
}
