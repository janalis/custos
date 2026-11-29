<?php
function orderedPrefixes(array $items) {
    $values = [];
    foreach ($items as $item) {
        $values[] = $item;
        <warning descr="Avoid repeatedly sorting a growing collection; defer ordering when possible.">sort($values)</warning>;
    }
}
