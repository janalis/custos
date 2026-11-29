<?php
function collect($items) {
    $state = [];
    foreach ($items as $item) {
        $state['errors'][] = $item;
        echo <warning descr="Avoid repeatedly serializing growing state; process only the retained data needed.">serialize($state)</warning>;
    }
}
