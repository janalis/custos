<?php
function window_minima(array $values, int $width) {
    $result = [];
    <warning descr="Maintain a monotonic window queue: O(n*w) repeated slicing and extremum scans can become amortized O(n) time with O(n) auxiliary space.">for ($i = 0; $i <= count($values) - $width; $i++) {
        $result[] = min(array_slice($values, $i, $width));
    }</warning>
    return $result;
}
