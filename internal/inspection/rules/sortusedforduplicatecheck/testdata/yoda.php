<?php
function duplicates(array $items) {
    <warning descr="Track seen integers: sorting for duplicates can become expected O(n) time with O(n) auxiliary space.">sort($items)</warning>;
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i - 1] === $items[$i]) {
            return true;
        }
    }
    return false;
}

function looseDuplicates(array $items) {
    sort($items);
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i - 1] == $items[$i]) {
            return true;
        }
    }
    return false;
}

function previousOnly(array $items) {
    sort($items);
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i - 1] === $items[$i - 1]) {
            return true;
        }
    }
    return false;
}
