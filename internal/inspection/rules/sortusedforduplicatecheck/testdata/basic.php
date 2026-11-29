<?php
function duplicates(array $items) {
    <warning descr="Track seen integers: sorting for duplicates can become expected O(n) time with O(n) auxiliary space.">sort($items)</warning>;
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i] === $items[$i - 1]) {
            return true;
        }
    }
    return false;
}
