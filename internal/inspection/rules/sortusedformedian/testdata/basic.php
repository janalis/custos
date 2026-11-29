<?php
function middle(array $values) {
    <warning descr="Select the middle value directly: O(n log n) full sorting can become worst-case O(n) time with O(n) auxiliary space.">sort($values)</warning>;
    return $values[intdiv(count($values), 2)];
}
