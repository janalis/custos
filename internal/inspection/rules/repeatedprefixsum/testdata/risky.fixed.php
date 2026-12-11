<?php
function totals(array $values) {
    $__custosTotal = 0;
    $__custosResult = [];
    foreach ($values as $__custosValue) {
        if (!\is_int($__custosValue) || $__custosValue < 0 || $__custosValue > \PHP_INT_MAX - $__custosTotal) {
            $result = [];
            for ($i = 1; $i <= count($values); $i++) {
                $result[] = array_sum(array_slice($values, 0, $i));
            }
            return $result;
        }
        $__custosTotal += $__custosValue;
        $__custosResult[] = $__custosTotal;
    }

    return $__custosResult;
}
