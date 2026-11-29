<?php
function loose_comparison(string $remaining) {
    $result = [];
    while ($remaining != '') {
        $result[] = $remaining[0];
        $remaining = substr($remaining, 1);
    }
    return $result;
}
function changed_offset(string $remaining) {
    $result = [];
    while ($remaining !== '') {
        $result[] = $remaining[0];
        $remaining = substr($remaining, 2);
    }
    return $result;
}
