<?php
function positions(string $text, array $needles) {
    $result = [];
    <warning descr="Index first byte positions: O(n*m) repeated searching can become O(n+m) time for single-byte needles.">foreach ($needles as $needle) {
        $result[] = strpos($text, $needle);
    }</warning>
    return $result;
}
