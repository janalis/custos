<?php
function looseFilter(array $left, array $right) {
    $result = [];
    foreach ($left as $value) {
        if (in_array($value, $right)) {
            $result[] = $value;
        }
    }
    return $result;
}
function referenceFilter(array $left, array $right) {
    $result = [];
    foreach ($left as &$value) {
        if (in_array($value, $right, true)) {
            $result[] = $value;
        }
    }
    return $result;
}
