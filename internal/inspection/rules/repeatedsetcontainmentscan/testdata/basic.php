<?php
function containsAll(array $needles, array $haystack) {
    <warning descr="Index strict membership once: repeated scans can become expected O(n+m) set containment checks.">foreach ($needles as $needle) {
        if (!in_array($needle, $haystack, true)) {
            return false;
        }
    }</warning>
    return true;
}
