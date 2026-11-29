<?php
function rotateList(array $values, int $steps) {
    <warning descr="Rotate a list with two slices: repeated shifts can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $steps; $i++) {
        $first = array_shift($values);
        $values[] = $first;
    }</warning>
    return $values;
}
