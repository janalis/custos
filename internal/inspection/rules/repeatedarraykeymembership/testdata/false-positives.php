<?php
function looseKeys(array $needles, array $map) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = in_array($needle, array_keys($map), false);
    }
    return $result;
}
function filteredKeys(array $needles, array $map) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = in_array($needle, array_keys($map, null), true);
    }
    return $result;
}
function namedKeys(array $needles, array $map) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = in_array($needle, array_keys(wrong: $map), true);
    }
    return $result;
}
