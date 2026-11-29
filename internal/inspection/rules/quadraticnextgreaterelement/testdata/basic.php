<?php
function nextGreater(array $values) {
    $size = count($values);
    $out = [];
    <warning descr="Resolve next-greater values with a monotonic stack: quadratic searches can become O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $size; $i++) {
        $next = null;
        for ($j = $i + 1; $j < $size; $j++) {
            if ($values[$j] > $values[$i]) {
                $next = $values[$j];
                break;
            }
        }
        $out[] = $next;
    }</warning>
    return $out;
}
