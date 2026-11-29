<?php
function prefixFlags(array $texts, array $prefixes) {
    $out = [];
    <warning descr="Index prefix bytes once: repeated prefix-set scans can become O(B+T) expected time with O(B) auxiliary space.">foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_starts_with($text, $prefix)) {
                $found = true;
                break;
            }
        }
        $out[] = $found;
    }</warning>
    return $out;
}
