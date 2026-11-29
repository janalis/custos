<?php
function substringFlags(array $texts, array $prefixes) {
    $out = [];
    <warning descr="Index substring bytes once: repeated substring-set scans can become O(B+T) expected time with O(B) auxiliary space.">foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_contains($text, $prefix)) {
                $found = true;
                break;
            }
        }
        $out[] = $found;
    }</warning>
    return $out;
}
