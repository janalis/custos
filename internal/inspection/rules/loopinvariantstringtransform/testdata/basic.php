<?php
function compute(array $items, string $text) {
    
    foreach ($items as $item) {
        $out[] = <warning descr="Cache the invariant computation at its first use in this loop.">strrev($text)</warning>;
    }
    return $out;
}
