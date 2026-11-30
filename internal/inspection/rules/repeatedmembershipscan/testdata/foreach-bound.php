<?php
/** @param int[][] $groups */
function boundHaystack(array $groups, array $items) {
    foreach ($groups as $hay) {
        foreach ($items as $v) {
            if (<warning descr="Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types.">in_array($v, $hay, true)</warning>) {
                echo $v;
            }
        }
    }
}
