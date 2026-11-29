<?php function ranks(array $values,array $queries) {
$__custosRankCount = \count($values);
if ($__custosRankCount < 2 || \count($queries) < $__custosRankCount) {unset($__custosRankSorted,$__custosRankValue,$__custosRankQuery,$__custosRankKey,$__custosRankCount,$__custosRankLeft,$__custosRankRight,$__custosRankMid,$__custosRankResult); $result=[]; foreach($queries as $query) { $rank=0; foreach($values as $value) { if($value<$query) { $rank++; } } $result[]=$rank; } return $result; }
foreach ($values as $__custosRankKey => $__custosRankValue) {if (!\is_int($__custosRankValue) || \ReflectionReference::fromArrayElement($values, $__custosRankKey) !== null) {unset($__custosRankSorted,$__custosRankValue,$__custosRankQuery,$__custosRankKey,$__custosRankCount,$__custosRankLeft,$__custosRankRight,$__custosRankMid,$__custosRankResult); $result=[]; foreach($queries as $query) { $rank=0; foreach($values as $value) { if($value<$query) { $rank++; } } $result[]=$rank; } return $result; }}
foreach ($queries as $__custosRankKey => $__custosRankQuery) {if (!\is_int($__custosRankQuery) || \ReflectionReference::fromArrayElement($queries, $__custosRankKey) !== null) {unset($__custosRankSorted,$__custosRankValue,$__custosRankQuery,$__custosRankKey,$__custosRankCount,$__custosRankLeft,$__custosRankRight,$__custosRankMid,$__custosRankResult); $result=[]; foreach($queries as $query) { $rank=0; foreach($values as $value) { if($value<$query) { $rank++; } } $result[]=$rank; } return $result; }}
$__custosRankSorted = \array_values($values);
\sort($__custosRankSorted, \SORT_REGULAR);
$__custosRankResult = array();
foreach ($queries as $__custosRankQuery) {
$__custosRankLeft = 0;
$__custosRankRight = $__custosRankCount;
while ($__custosRankLeft < $__custosRankRight) {
$__custosRankMid = $__custosRankLeft + \intdiv($__custosRankRight - $__custosRankLeft, 2);
if ($__custosRankSorted[$__custosRankMid] < $__custosRankQuery) {$__custosRankLeft = $__custosRankMid + 1;} else {$__custosRankRight = $__custosRankMid;}
}
$__custosRankResult[] = $__custosRankLeft;
}
return $__custosRankResult;
}
