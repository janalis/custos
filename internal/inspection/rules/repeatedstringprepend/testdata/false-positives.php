<?php
function appendInstead(array $fragments) {
    $result = '';
    foreach ($fragments as $fragment) {
        $result = $result . $fragment;
    }
    return $result;
}
function includeKeys(array $fragments) {
    $result = '';
    foreach ($fragments as $key => $fragment) {
        $result = $fragment . $result;
    }
    return $result;
}
function prependAndObserve(array $fragments) {
    $result = '';
    foreach ($fragments as $fragment) {
        $result = $fragment . $result;
        echo $result;
    }
    return $result;
}
