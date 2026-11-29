<?php
function rangeMasks(array $values, array $queries) {
    $out = [];
    foreach ($queries as $query) {
        $mask = 0;
        foreach (array_slice($values, $query[0], $query[1]) as $value) {
            $mask &= $value;
        }
        $out[] = $mask;
    }
    return $out;
}
