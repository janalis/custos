<?php
function requirements(array $packages, array $devNames) {
    $out = [];
    foreach ($packages as $package) {
        if (<warning descr="Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types.">in_array($package['name'], $devNames, true)</warning>) {
            continue;
        }
        foreach ($package['requires'] as $link) {
            $out[] = $link;
        }
    }
    return $out;
}
