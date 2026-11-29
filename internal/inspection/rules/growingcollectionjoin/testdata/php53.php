<?php
function renderPrefixes(array $items) {
    $values = array();
    foreach ($items as $item) {
        if (is_string($item)) {
            $values[] = $item;
            echo <warning descr="Avoid repeatedly joining a growing collection; defer rendering when possible.">implode(',', $values)</warning>;
        }
    }
}
