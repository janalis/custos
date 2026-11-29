<?php
function distinctPrefixes(array $items) {
    $values = array();
    foreach ($items as $item) {
        if (is_string($item)) {
            $values[] = $item;
            echo count(<warning descr="Avoid repeatedly deduplicating a growing collection; maintain membership incrementally when valid.">array_unique($values)</warning>);
        }
    }
}
