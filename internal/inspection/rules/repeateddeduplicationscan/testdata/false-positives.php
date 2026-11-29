<?php
function looseValues(array $values) {
    $result = [];
    foreach ($values as $value) {
        if (!in_array($value, $result)) {
            $result[] = $value;
        }
    }
    return $result;
}
function referenceValues(array $values) {
    $result = [];
    foreach ($values as &$value) {
        if (!in_array($value, $result, true)) {
            $result[] = $value;
        }
    }
    return $result;
}
