<?php
function intervalSums(array $values, array $queries) {
    $result = [];
    <warning descr="Sort once for interval sums: repeated scans can become expected O((n+q)*log(n)) time.">foreach ($queries as $query) {
        $sum = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
    }</warning>
    return $result;
}
