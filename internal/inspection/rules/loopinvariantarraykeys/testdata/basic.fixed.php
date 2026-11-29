<?php
function compute(array $items) {
    $data = [1, 2, 3];
    $__custosInvariant111 = null;
    foreach ($items as $item) {
        $out[] = ($__custosInvariant111 ??= array_keys($data));
    }
    unset($__custosInvariant111);
    return $out;
}
