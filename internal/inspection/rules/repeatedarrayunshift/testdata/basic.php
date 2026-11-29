<?php
function reversed(array $items) {
    $result = [];
    <warning descr="Reverse the array values directly: O(n²) repeated prepending becomes O(n) for a scalar array.">foreach ($items as $value) {
        array_unshift($result, $value);
    }</warning>
    return $result;
}
