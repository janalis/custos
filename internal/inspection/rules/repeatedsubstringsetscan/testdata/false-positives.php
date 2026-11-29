<?php
function ordinaryChecks(array $texts, array $patternes) {
    $out = [];
    foreach ($texts as $text) {
        $out[] = str_contains($text, 'a');
    }
    return $out;
}
function customBehavior(array $texts, array $patternes) {
    $out = [];
    foreach ($texts as $text) {
        $found = false;
        foreach ($patternes as $pattern) {
            if (str_contains($text, $pattern)) {
                $found = true;
            }
        }
        $out[] = $found;
    }
    return $out;
}
