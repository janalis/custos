<?php
function differentRotation(array $values, int $steps) {
    for ($i = 0; $i < $steps; $i++) {
        $first = array_shift($values);
        $values[0] = $first;
    }
    return $values;
}
