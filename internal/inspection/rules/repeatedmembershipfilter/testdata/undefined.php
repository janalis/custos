<?php
function undefinedHaystack(array $left) {
    /** @var int[] $right */
    $result = [];
    foreach ($left as $value) {
        if (<warning descr="Index membership once: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space; preserve left duplicates and first-to-last order.">in_array($value, $right, true)</warning>) {
            $result[] = $value;
        }
    }
    echo count($result);
}
