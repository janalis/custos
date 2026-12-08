<?php
function suffixesMirrored(string $text, array $needles) {
    $result = [];
    <warning descr="Test suffixes directly: replace repeated whole-string searches with suffix comparisons; preserve empty needles and binary strings.">foreach ($needles as $needle) {
        $result[] = strlen($text) - strlen($needle) === strrpos($text, $needle);
    }</warning>
    return $result;
}
function suffixesLoose(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strlen($text) - strlen($needle) == strrpos($text, $needle);
    }
    return $result;
}
