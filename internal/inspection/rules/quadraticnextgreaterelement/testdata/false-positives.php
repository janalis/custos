<?php
function nonStrictNext(array $values) {
    $size = count($values);
    $out = [];
    for ($i = 0; $i < $size; $i++) {
        $next = null;
        for ($j = $i + 1; $j < $size; $j++) {
            if ($values[$j] >= $values[$i]) {
                $next = $values[$j];
                break;
            }
        }
        $out[] = $next;
    }
    return $out;
}
