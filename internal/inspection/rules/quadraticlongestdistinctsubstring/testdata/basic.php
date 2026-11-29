<?php
function distinctLength(string $text) {
    $size = strlen($text);
    $best = 0;
    <warning descr="Track last byte positions to avoid rescanning distinct-byte windows.">for ($i = 0; $i < $size; $i++) {
        $seen = [];
        for ($j = $i; $j < $size; $j++) {
            if (isset($seen[$text[$j]])) {
                break;
            }
            $seen[$text[$j]] = true;
            if ($j - $i + 1 > $best) {
                $best = $j - $i + 1;
            }
        }
    }</warning>
    return $best;
}
