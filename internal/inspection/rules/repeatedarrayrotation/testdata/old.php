<?php
function rotateList(array $values, int $steps) {
    for ($i = 0; $i < $steps; $i++) {
        $first = array_shift($values);
        $values[] = $first;
    }
    return $values;
}
