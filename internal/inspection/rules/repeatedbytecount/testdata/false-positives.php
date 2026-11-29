<?php
function explicitOffset(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = substr_count($text, $needle, 1);
    }
    return $result;
}
function keyedCount(string $text, array $needles) {
    $result = [];
    foreach ($needles as $key => $needle) {
        $result[] = substr_count($text, $needle);
    }
    return $result;
}
function invalidNamedBinding(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = substr_count(wrong: $text, needle: $needle);
    }
    return $result;
}
