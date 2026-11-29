<?php
function has_pair(array $values, int $target) {
    $n = count($values);
    <warning descr="Look up integer complements: O(n²) pair searching can become expected O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($values[$i] + $values[$j] === $target) {
                return true;
            }
        }
    }</warning>
    return false;
}
