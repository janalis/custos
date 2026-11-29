<?php
function drain(array $items) {
    $result = [];
    <warning descr="Collect the array values directly: O(n²) repeated front removal becomes O(n) for a scalar array.">while (!empty($items)) {
        $result[] = array_shift($items);
    }</warning>
    return $result;
}
