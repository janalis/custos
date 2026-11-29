<?php
function ordinaryChecks(array $texts, array $prefixes) {
    $out = [];
    foreach ($texts as $text) {
        $out[] = str_starts_with($text, 'a');
    }
    return $out;
}
function customBehavior(array $texts, array $prefixes) {
    $out = [];
    foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_starts_with($text, $prefix)) {
                $found = true;
            }
        }
        $out[] = $found;
    }
    return $out;
}
