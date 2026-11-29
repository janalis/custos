<?php
function explicitOffset(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strpos($text, $needle, 1);
    }
    return $result;
}
function keyedSearch(string $text, array $needles) {
    $result = [];
    foreach ($needles as $key => $needle) {
        $result[] = strpos($text, $needle);
    }
    return $result;
}
function invalidNamedBinding(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strpos(wrong: $text, needle: $needle);
    }
    return $result;
}
