<?php
function bytes(string $remaining) {
    $result = [];
    while ($remaining !== '') {
        $result[] = $remaining[0];
        $remaining = substr($remaining, 1);
    }
    return $result;
}
