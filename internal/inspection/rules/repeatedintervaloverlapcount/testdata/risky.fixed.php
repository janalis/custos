<?php
function overlap_counts(array $values,array $queries){
$__custosOverlapCount = \count($values);
if ($__custosOverlapCount < 2 || \count($queries) < $__custosOverlapCount) {unset($__custosOverlapCount,$__custosOverlapKey,$__custosOverlapRow,$__custosOverlapStarts,$__custosOverlapEnds,$__custosOverlapLower,$__custosOverlapUpper,$__custosOverlapQueryKey,$__custosOverlapQuery,$__custosOverlapResult);$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}return $result;}
$__custosOverlapStarts = array();
$__custosOverlapEnds = array();
foreach ($values as $__custosOverlapKey => $__custosOverlapRow) {
if (!\is_array($__custosOverlapRow) || \count($__custosOverlapRow) !== 2 || !\array_key_exists(0, $__custosOverlapRow) || !\array_key_exists(1, $__custosOverlapRow) || !\is_int($__custosOverlapRow[0]) || !\is_int($__custosOverlapRow[1]) || $__custosOverlapRow[0] > $__custosOverlapRow[1] || \ReflectionReference::fromArrayElement($values, $__custosOverlapKey) !== null || \ReflectionReference::fromArrayElement($__custosOverlapRow, 0) !== null || \ReflectionReference::fromArrayElement($__custosOverlapRow, 1) !== null) {unset($__custosOverlapCount,$__custosOverlapKey,$__custosOverlapRow,$__custosOverlapStarts,$__custosOverlapEnds,$__custosOverlapLower,$__custosOverlapUpper,$__custosOverlapQueryKey,$__custosOverlapQuery,$__custosOverlapResult);$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}return $result;}
$__custosOverlapStarts[] = $__custosOverlapRow[0];
$__custosOverlapEnds[] = $__custosOverlapRow[1];
}
foreach ($queries as $__custosOverlapQueryKey => $__custosOverlapQuery) {
if (!\is_array($__custosOverlapQuery) || \count($__custosOverlapQuery) !== 2 || !\array_key_exists(0, $__custosOverlapQuery) || !\array_key_exists(1, $__custosOverlapQuery) || !\is_int($__custosOverlapQuery[0]) || !\is_int($__custosOverlapQuery[1]) || $__custosOverlapQuery[0] > $__custosOverlapQuery[1] || \ReflectionReference::fromArrayElement($queries, $__custosOverlapQueryKey) !== null || \ReflectionReference::fromArrayElement($__custosOverlapQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosOverlapQuery, 1) !== null) {unset($__custosOverlapCount,$__custosOverlapKey,$__custosOverlapRow,$__custosOverlapStarts,$__custosOverlapEnds,$__custosOverlapLower,$__custosOverlapUpper,$__custosOverlapQueryKey,$__custosOverlapQuery,$__custosOverlapResult);$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}return $result;}
}
\sort($__custosOverlapStarts);
\sort($__custosOverlapEnds);
$__custosOverlapLower = static function (array $__custosOverlapItems, int $__custosOverlapNeedle) {
$__custosOverlapLeft = 0;
$__custosOverlapRight = \count($__custosOverlapItems);
while ($__custosOverlapLeft < $__custosOverlapRight) {
$__custosOverlapMiddle = $__custosOverlapLeft + \intdiv($__custosOverlapRight - $__custosOverlapLeft, 2);
if ($__custosOverlapItems[$__custosOverlapMiddle] < $__custosOverlapNeedle) {$__custosOverlapLeft = $__custosOverlapMiddle + 1;} else {$__custosOverlapRight = $__custosOverlapMiddle;}
}
return $__custosOverlapLeft;
};
$__custosOverlapUpper = static function (array $__custosOverlapItems, int $__custosOverlapNeedle) {
$__custosOverlapLeft = 0;
$__custosOverlapRight = \count($__custosOverlapItems);
while ($__custosOverlapLeft < $__custosOverlapRight) {
$__custosOverlapMiddle = $__custosOverlapLeft + \intdiv($__custosOverlapRight - $__custosOverlapLeft, 2);
if ($__custosOverlapItems[$__custosOverlapMiddle] <= $__custosOverlapNeedle) {$__custosOverlapLeft = $__custosOverlapMiddle + 1;} else {$__custosOverlapRight = $__custosOverlapMiddle;}
}
return $__custosOverlapLeft;
};
$__custosOverlapResult = array();
foreach ($queries as $__custosOverlapQuery) {
$__custosOverlapResult[] = $__custosOverlapUpper($__custosOverlapStarts, $__custosOverlapQuery[1]) - $__custosOverlapLower($__custosOverlapEnds, $__custosOverlapQuery[0]);
}
return $__custosOverlapResult;
}
