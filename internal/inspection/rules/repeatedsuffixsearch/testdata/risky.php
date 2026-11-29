<?php
function suffixes(string $text, array $needles) {
    $result = [];
    <warning descr="Test suffixes directly: replace repeated whole-string searches with suffix comparisons; preserve empty needles and binary strings.">foreach ($needles as $needle) {
        $result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);
    }</warning>
    return $result;
}
