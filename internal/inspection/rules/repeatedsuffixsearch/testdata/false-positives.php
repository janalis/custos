<?php
function looseSuffixes(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strrpos($text, $needle) == strlen($text) - strlen($needle);
    }
    return $result;
}
function offsetSuffixes(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strrpos($text, $needle, 1) === strlen($text) - strlen($needle);
    }
    return $result;
}
