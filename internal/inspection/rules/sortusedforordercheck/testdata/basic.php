<?php
function ordered(array $items) {
    $copy = $items;
    <warning descr="Check adjacent integers: sorting a copy can become an O(n) order check with O(1) auxiliary space.">sort($copy)</warning>;
    return $copy === $items;
}
