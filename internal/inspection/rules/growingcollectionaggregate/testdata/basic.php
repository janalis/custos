<?php
function totals(array $items) {
    $values = [];
    foreach ($items as $item) {
        if (is_int($item)) {
            $values[] = $item;
            echo <warning descr="Avoid repeatedly aggregating a growing collection; maintain an incremental result when valid.">array_sum($values)</warning>;
        }
    }
}
