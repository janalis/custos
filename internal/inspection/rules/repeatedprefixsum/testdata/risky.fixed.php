<?php
function totals(array $values) {
$__custosPrefixTotal = 0;
$__custosPrefixResult = array();
foreach ($values as $__custosPrefixValue) {
if (!\is_int($__custosPrefixValue) || $__custosPrefixValue < 0 || $__custosPrefixValue > \PHP_INT_MAX - $__custosPrefixTotal) {unset($__custosPrefixValue, $__custosPrefixResult, $__custosPrefixTotal);
    $result = [];
    for ($i = 1; $i <= count($values); $i++) {
        $result[] = array_sum(array_slice($values, 0, $i));
    }
    return $result;
}
$__custosPrefixTotal += $__custosPrefixValue;
$__custosPrefixResult[] = $__custosPrefixTotal;
}
return $__custosPrefixResult;
}
