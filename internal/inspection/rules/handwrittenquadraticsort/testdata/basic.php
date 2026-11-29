<?php
function ordered(array $items) {
    $n = count($items);
    <warning descr="Replace the adjacent-swap sort: O(n²) comparisons can become expected O(n*log(n)) for an integer list.">for ($i = 0; $i < $n; $i++) {
        for ($j = 0; $j < $n - $i - 1; $j++) {
            if ($items[$j] > $items[$j + 1]) {
                $saved = $items[$j];
                $items[$j] = $items[$j + 1];
                $items[$j + 1] = $saved;
            }
        }
    }</warning>
    return $items;
}
