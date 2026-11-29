<?php
function compute(array $items) {
    $data = [1, 2, 3];
    foreach ($items as $item) {
        $out[] = <warning descr="Cache the invariant computation at its first use in this loop.">array_keys($data)</warning>;
    }
    return $out;
}
