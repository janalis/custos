<?php
function windows(array $values, int $width) {
    $result = [];
    <warning descr="Maintain a rolling window total: O(n*w) repeated slicing and summing can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i <= count($values) - $width; $i++) {
        $result[] = array_sum(array_slice($values, $i, $width));
    }</warning>
    return $result;
}
