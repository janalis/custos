<?php
function keyMembership(array $needles, array $map) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = <warning descr="Look up integer and noncoercing string keys: eligible checks become expected O(1).">in_array($needle, array_keys($map), true)</warning>;
    }
    return $result;
}
