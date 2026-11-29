<?php
function smallest(array $values) {
    <warning descr="Find the extremum directly: sorting only to read its first value can become O(n) time with O(1) auxiliary space.">sort($values)</warning>;
    return $values[0];
}
