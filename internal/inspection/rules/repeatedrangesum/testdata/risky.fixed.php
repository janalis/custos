<?php
function totals(array $values, array $queries) {
if ($queries === array()) {return array();}
$__custosRangePrefixes = array(0);
$__custosRangeTotal = 0;
foreach ($values as $__custosRangeKey => $__custosRangeValue) {
if (!\is_int($__custosRangeValue) || $__custosRangeValue < 0 || \ReflectionReference::fromArrayElement($values, $__custosRangeKey) !== null || $__custosRangeValue > \PHP_INT_MAX - $__custosRangeTotal) {unset($__custosRangePrefixes,$__custosRangeTotal,$__custosRangeValue,$__custosRangeKey,$__custosRangeCount,$__custosRangeQuery,$__custosRangeQueryKey,$__custosRangeOffset,$__custosRangeLength,$__custosRangeEnd,$__custosRangeResult);
    $result = [];
    foreach ($queries as $query) {
        $result[] = array_sum(array_slice($values, $query[0], $query[1]));
    }
    return $result;
}
$__custosRangeTotal += $__custosRangeValue;
$__custosRangePrefixes[] = $__custosRangeTotal;
}
$__custosRangeCount = \count($values);
$__custosRangeResult = array();
foreach ($queries as $__custosRangeQueryKey => $__custosRangeQuery) {
if (!\is_array($__custosRangeQuery) || \count($__custosRangeQuery) !== 2 || !\array_key_exists(0, $__custosRangeQuery) || !\array_key_exists(1, $__custosRangeQuery) || !\is_int($__custosRangeQuery[0]) || !\is_int($__custosRangeQuery[1]) || $__custosRangeQuery[0] < 0 || $__custosRangeQuery[1] < 0 || \ReflectionReference::fromArrayElement($queries, $__custosRangeQueryKey) !== null || \ReflectionReference::fromArrayElement($__custosRangeQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosRangeQuery, 1) !== null) {unset($__custosRangePrefixes,$__custosRangeTotal,$__custosRangeValue,$__custosRangeKey,$__custosRangeCount,$__custosRangeQuery,$__custosRangeQueryKey,$__custosRangeOffset,$__custosRangeLength,$__custosRangeEnd,$__custosRangeResult);
    $result = [];
    foreach ($queries as $query) {
        $result[] = array_sum(array_slice($values, $query[0], $query[1]));
    }
    return $result;
}
$__custosRangeOffset = $__custosRangeQuery[0];
if ($__custosRangeOffset > $__custosRangeCount) {$__custosRangeOffset = $__custosRangeCount;}
$__custosRangeLength = $__custosRangeQuery[1];
if ($__custosRangeLength > $__custosRangeCount - $__custosRangeOffset) {$__custosRangeLength = $__custosRangeCount - $__custosRangeOffset;}
$__custosRangeEnd = $__custosRangeOffset + $__custosRangeLength;
$__custosRangeResult[] = $__custosRangePrefixes[$__custosRangeEnd] - $__custosRangePrefixes[$__custosRangeOffset];
}
return $__custosRangeResult;
}
