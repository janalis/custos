<?php
function compute(array $items, string $text) {
    
    $__custosInvariant107 = null;
    foreach ($items as $item) {
        $out[] = ($__custosInvariant107 ??= strrev($text));
    }
    unset($__custosInvariant107);
    return $out;
}
