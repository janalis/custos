<?php
function looseContainment(array $needles, array $haystack) {
    foreach ($needles as $needle) {
        if (!in_array($needle, $haystack, false)) {
            return false;
        }
    }
    return true;
}
function observingKeys(array $needles, array $haystack) {
    foreach ($needles as $key => $needle) {
        if (!in_array($needle, $haystack, true)) {
            return false;
        }
    }
    return true;
}
function invalidNamedBinding(array $needles, array $haystack) {
    foreach ($needles as $needle) {
        if (!in_array(wrong: $needle, haystack: $haystack, strict: true)) {
            return false;
        }
    }
    return true;
}
