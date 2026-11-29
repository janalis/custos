<?php
function totals(array $values) {
    $result = [];
    <warning descr="Maintain a running prefix total: O(n²) repeated slicing and summing can become O(n) time with O(1) auxiliary space.">for ($i = 1; $i <= count($values); $i++) {
        $result[] = array_sum(array_slice($values, 0, $i));
    }</warning>
    return $result;
}
