<?php
function distinctWindows(array $items, int $width) {
    $result = [];
    <warning descr="Maintain rolling distinct counts: repeated slice deduplication can become expected O(n) time for integer windows.">for ($i = 0; $i <= count($items) - $width; $i++) {
        $result[] = count(array_unique(array_slice($items, $i, $width)));
    }</warning>
    return $result;
}
