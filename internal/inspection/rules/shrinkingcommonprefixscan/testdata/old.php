<?php
function common_prefix(array $strings) {
    $prefix = $strings[0];
    <warning descr="Compare prefix bytes directly: repeated searching and trimming can become O(T+n) time with O(P) temporary space.">foreach ($strings as $string) {
        while (strpos($string, $prefix) !== 0) {
            $prefix = substr($prefix, 0, -1);
        }
    }</warning>
    return $prefix;
}
