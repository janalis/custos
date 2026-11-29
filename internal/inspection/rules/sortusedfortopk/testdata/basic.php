<?php
function smallest_three(array $values) {
    <warning descr="Retain only the requested sorted prefix: O(n log n) full sorting can become O(n log(k+1)) time with O(k) heap storage.">sort($values)</warning>;
    return array_slice($values, 0, 3);
}
