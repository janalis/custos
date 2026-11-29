<?php
function looseGroups(array $keys, array $rows) {
    $groups = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($row['kind'] == $key) {
                $groups[$key][] = $row;
            }
        }
    }
    return $groups;
}
function mutableGroups(array $keys, array $rows) {
    $groups = [];
    foreach ($keys as $key) {
        foreach ($rows as &$row) {
            if ($row['kind'] === $key) {
                $groups[$key][] = $row;
            }
        }
    }
    return $groups;
}
function missingKeyOutput(array $keys, array $rows) {
    $groups = [];
    foreach ($keys as $key) {
        $groups[$key] = [];
        foreach ($rows as $row) {
            if ($row['kind'] === $key) {
                $groups[$key][] = $row;
            }
        }
    }
    return $groups;
}
