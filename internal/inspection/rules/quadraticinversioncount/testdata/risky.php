<?php
function inversions(array $values) {
    $total = 0;
    $n = count($values);
    <warning descr="Count earlier larger ranks: O(n²) pair comparisons can become O(n log n) time with O(n) auxiliary space.">for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($values[$i] > $values[$j]) {
                $total++;
            }
        }
    }</warning>
    return $total;
}
