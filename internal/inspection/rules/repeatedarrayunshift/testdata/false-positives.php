<?php
function prependAndObserve(array $items) {
    $result = [];
    foreach ($items as $value) {
        array_unshift($result, $value);
        echo count($result);
    }
    return $result;
}
function preserveKeysInLoop(array $items) {
    $result = [];
    foreach ($items as $key => $value) {
        array_unshift($result, $value);
    }
    return $result;
}
function preserveNamedCallFailure(array $items) {
    $result = [];
    foreach ($items as $value) {
        array_unshift(wrong: $result, values: $value);
    }
    return $result;
}
