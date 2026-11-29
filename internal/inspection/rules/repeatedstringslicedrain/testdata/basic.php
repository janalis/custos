<?php
function bytes(string $remaining) {
    $result = [];
    <warning descr="Split the string into bytes once: O(n²) repeated suffix copying can become O(n) time.">while ($remaining !== '') {
        $result[] = $remaining[0];
        $remaining = substr($remaining, 1);
    }</warning>
    return $result;
}
