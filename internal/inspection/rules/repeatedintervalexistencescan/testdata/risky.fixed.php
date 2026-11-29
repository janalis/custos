<?php function intervals(array $values,array $queries){
$__custosIntervalExistsCount = \count($values);
if ($__custosIntervalExistsCount < 2 || \count($queries) < $__custosIntervalExistsCount) {unset($__custosIntervalExistsCount,$__custosIntervalExistsKey,$__custosIntervalExistsValue,$__custosIntervalExistsSorted,$__custosIntervalExistsLower,$__custosIntervalExistsIndex,$__custosIntervalExistsQueryKey,$__custosIntervalExistsQuery,$__custosIntervalExistsResult);$result=[];foreach($queries as $query){$count=false;foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}}$result[]=$count;}return $result;}
foreach ($values as $__custosIntervalExistsKey => $__custosIntervalExistsValue) {
if (!\is_int($__custosIntervalExistsValue) || \ReflectionReference::fromArrayElement($values, $__custosIntervalExistsKey) !== null) {unset($__custosIntervalExistsCount,$__custosIntervalExistsKey,$__custosIntervalExistsValue,$__custosIntervalExistsSorted,$__custosIntervalExistsLower,$__custosIntervalExistsIndex,$__custosIntervalExistsQueryKey,$__custosIntervalExistsQuery,$__custosIntervalExistsResult);$result=[];foreach($queries as $query){$count=false;foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}}$result[]=$count;}return $result;}
}
$__custosIntervalExistsSorted = \array_values($values);
\sort($__custosIntervalExistsSorted);
$__custosIntervalExistsLower = static function (array $__custosIntervalExistsItems, int $__custosIntervalExistsNeedle) {
$__custosIntervalExistsLeft = 0;
$__custosIntervalExistsRight = \count($__custosIntervalExistsItems);
while ($__custosIntervalExistsLeft < $__custosIntervalExistsRight) {
$__custosIntervalExistsMiddle = $__custosIntervalExistsLeft + \intdiv($__custosIntervalExistsRight - $__custosIntervalExistsLeft, 2);
if ($__custosIntervalExistsItems[$__custosIntervalExistsMiddle] < $__custosIntervalExistsNeedle) {$__custosIntervalExistsLeft = $__custosIntervalExistsMiddle + 1;} else {$__custosIntervalExistsRight = $__custosIntervalExistsMiddle;}
}
return $__custosIntervalExistsLeft;
};
$__custosIntervalExistsResult = array();
foreach ($queries as $__custosIntervalExistsQueryKey => $__custosIntervalExistsQuery) {
if (!\is_array($__custosIntervalExistsQuery) || \count($__custosIntervalExistsQuery) !== 2 || !\array_key_exists(0, $__custosIntervalExistsQuery) || !\array_key_exists(1, $__custosIntervalExistsQuery) || !\is_int($__custosIntervalExistsQuery[0]) || !\is_int($__custosIntervalExistsQuery[1]) || \ReflectionReference::fromArrayElement($queries, $__custosIntervalExistsQueryKey) !== null || \ReflectionReference::fromArrayElement($__custosIntervalExistsQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosIntervalExistsQuery, 1) !== null) {unset($__custosIntervalExistsCount,$__custosIntervalExistsKey,$__custosIntervalExistsValue,$__custosIntervalExistsSorted,$__custosIntervalExistsLower,$__custosIntervalExistsIndex,$__custosIntervalExistsQueryKey,$__custosIntervalExistsQuery,$__custosIntervalExistsResult);$result=[];foreach($queries as $query){$count=false;foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}}$result[]=$count;}return $result;}
if ($__custosIntervalExistsQuery[0] > $__custosIntervalExistsQuery[1]) {$__custosIntervalExistsResult[] = false;continue;}
$__custosIntervalExistsIndex = $__custosIntervalExistsLower($__custosIntervalExistsSorted, $__custosIntervalExistsQuery[0]);
$__custosIntervalExistsResult[] = $__custosIntervalExistsIndex < $__custosIntervalExistsCount && $__custosIntervalExistsSorted[$__custosIntervalExistsIndex] <= $__custosIntervalExistsQuery[1];
}
return $__custosIntervalExistsResult;
}
