<?php
function frequencies(string $text, array $needles) {
    $result = [];
    <warning descr="Count byte frequencies once: O(n*m) repeated counting can become O(n+m) time for single-byte needles.">foreach ($needles as $needle) {
        $result[] = substr_count($text, $needle);
    }</warning>
    return $result;
}
