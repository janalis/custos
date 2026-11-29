<?php function distinctRanges(array $values,array $queries){
$__custosRangeDistinctCount = \count($values);
$__custosRangeDistinctQueryCount = \count($queries);
if ($__custosRangeDistinctCount < 2 || $__custosRangeDistinctQueryCount < $__custosRangeDistinctCount || $__custosRangeDistinctCount >= \PHP_INT_MAX) {unset($__custosRangeDistinctCount,$__custosRangeDistinctKey,$__custosRangeDistinctValue,$__custosRangeDistinctValues,$__custosRangeDistinctQueryCount,$__custosRangeDistinctQueryKey,$__custosRangeDistinctQuery,$__custosRangeDistinctOffset,$__custosRangeDistinctLength,$__custosRangeDistinctEnd,$__custosRangeDistinctPosition,$__custosRangeDistinctByEnd,$__custosRangeDistinctResult,$__custosRangeDistinctTree,$__custosRangeDistinctLast,$__custosRangeDistinctIndex,$__custosRangeDistinctStep,$__custosRangeDistinctLow,$__custosRangeDistinctRequest,$__custosRangeDistinctPrefix);$result=[];foreach($queries as $query){$result[]=count(array_unique(array_slice($values,$query[0],$query[1])));}return $result;}
foreach ($values as $__custosRangeDistinctKey => $__custosRangeDistinctValue) {
if (!\is_int($__custosRangeDistinctValue) || \ReflectionReference::fromArrayElement($values, $__custosRangeDistinctKey) !== null) {unset($__custosRangeDistinctCount,$__custosRangeDistinctKey,$__custosRangeDistinctValue,$__custosRangeDistinctValues,$__custosRangeDistinctQueryCount,$__custosRangeDistinctQueryKey,$__custosRangeDistinctQuery,$__custosRangeDistinctOffset,$__custosRangeDistinctLength,$__custosRangeDistinctEnd,$__custosRangeDistinctPosition,$__custosRangeDistinctByEnd,$__custosRangeDistinctResult,$__custosRangeDistinctTree,$__custosRangeDistinctLast,$__custosRangeDistinctIndex,$__custosRangeDistinctStep,$__custosRangeDistinctLow,$__custosRangeDistinctRequest,$__custosRangeDistinctPrefix);$result=[];foreach($queries as $query){$result[]=count(array_unique(array_slice($values,$query[0],$query[1])));}return $result;}
}
$__custosRangeDistinctValues = \array_values($values);
$__custosRangeDistinctByEnd = array();
$__custosRangeDistinctResult = \array_fill(0, $__custosRangeDistinctQueryCount, 0);
$__custosRangeDistinctPosition = 0;
foreach ($queries as $__custosRangeDistinctQueryKey => $__custosRangeDistinctQuery) {
if (!\is_array($__custosRangeDistinctQuery) || \count($__custosRangeDistinctQuery) !== 2 || !\array_key_exists(0, $__custosRangeDistinctQuery) || !\array_key_exists(1, $__custosRangeDistinctQuery) || !\is_int($__custosRangeDistinctQuery[0]) || !\is_int($__custosRangeDistinctQuery[1]) || $__custosRangeDistinctQuery[0] < 0 || $__custosRangeDistinctQuery[1] < 0 || \ReflectionReference::fromArrayElement($queries, $__custosRangeDistinctQueryKey) !== null || \ReflectionReference::fromArrayElement($__custosRangeDistinctQuery, 0) !== null || \ReflectionReference::fromArrayElement($__custosRangeDistinctQuery, 1) !== null) {unset($__custosRangeDistinctCount,$__custosRangeDistinctKey,$__custosRangeDistinctValue,$__custosRangeDistinctValues,$__custosRangeDistinctQueryCount,$__custosRangeDistinctQueryKey,$__custosRangeDistinctQuery,$__custosRangeDistinctOffset,$__custosRangeDistinctLength,$__custosRangeDistinctEnd,$__custosRangeDistinctPosition,$__custosRangeDistinctByEnd,$__custosRangeDistinctResult,$__custosRangeDistinctTree,$__custosRangeDistinctLast,$__custosRangeDistinctIndex,$__custosRangeDistinctStep,$__custosRangeDistinctLow,$__custosRangeDistinctRequest,$__custosRangeDistinctPrefix);$result=[];foreach($queries as $query){$result[]=count(array_unique(array_slice($values,$query[0],$query[1])));}return $result;}
$__custosRangeDistinctOffset = $__custosRangeDistinctQuery[0];
if ($__custosRangeDistinctOffset > $__custosRangeDistinctCount) {$__custosRangeDistinctOffset = $__custosRangeDistinctCount;}
$__custosRangeDistinctLength = $__custosRangeDistinctQuery[1];
if ($__custosRangeDistinctLength > $__custosRangeDistinctCount - $__custosRangeDistinctOffset) {$__custosRangeDistinctLength = $__custosRangeDistinctCount - $__custosRangeDistinctOffset;}
if ($__custosRangeDistinctLength !== 0) {
$__custosRangeDistinctEnd = $__custosRangeDistinctOffset + $__custosRangeDistinctLength;
$__custosRangeDistinctByEnd[$__custosRangeDistinctEnd][] = array($__custosRangeDistinctOffset, $__custosRangeDistinctPosition);
}
$__custosRangeDistinctPosition++;
}
$__custosRangeDistinctTree = \array_fill(0, $__custosRangeDistinctCount + 1, 0);
$__custosRangeDistinctLast = array();
$__custosRangeDistinctPrefix = static function (array $__custosRangeDistinctTree, int $__custosRangeDistinctAt) {
$__custosRangeDistinctSum = 0;
while ($__custosRangeDistinctAt > 0) {$__custosRangeDistinctSum += $__custosRangeDistinctTree[$__custosRangeDistinctAt]; $__custosRangeDistinctAt -= $__custosRangeDistinctAt & -$__custosRangeDistinctAt;}
return $__custosRangeDistinctSum;
};
for ($__custosRangeDistinctIndex = 0; $__custosRangeDistinctIndex < $__custosRangeDistinctCount; $__custosRangeDistinctIndex++) {
$__custosRangeDistinctValue = $__custosRangeDistinctValues[$__custosRangeDistinctIndex];
if (isset($__custosRangeDistinctLast[$__custosRangeDistinctValue])) {
$__custosRangeDistinctStep = $__custosRangeDistinctLast[$__custosRangeDistinctValue];
while ($__custosRangeDistinctStep <= $__custosRangeDistinctCount) {
--$__custosRangeDistinctTree[$__custosRangeDistinctStep];
$__custosRangeDistinctLow = $__custosRangeDistinctStep & -$__custosRangeDistinctStep;
if ($__custosRangeDistinctLow > $__custosRangeDistinctCount - $__custosRangeDistinctStep) {break;}
$__custosRangeDistinctStep += $__custosRangeDistinctLow;
}
}
$__custosRangeDistinctStep = $__custosRangeDistinctIndex + 1;
while ($__custosRangeDistinctStep <= $__custosRangeDistinctCount) {
++$__custosRangeDistinctTree[$__custosRangeDistinctStep];
$__custosRangeDistinctLow = $__custosRangeDistinctStep & -$__custosRangeDistinctStep;
if ($__custosRangeDistinctLow > $__custosRangeDistinctCount - $__custosRangeDistinctStep) {break;}
$__custosRangeDistinctStep += $__custosRangeDistinctLow;
}
$__custosRangeDistinctLast[$__custosRangeDistinctValue] = $__custosRangeDistinctIndex + 1;
if (isset($__custosRangeDistinctByEnd[$__custosRangeDistinctIndex + 1])) {
foreach ($__custosRangeDistinctByEnd[$__custosRangeDistinctIndex + 1] as $__custosRangeDistinctRequest) {
$__custosRangeDistinctResult[$__custosRangeDistinctRequest[1]] = $__custosRangeDistinctPrefix($__custosRangeDistinctTree, $__custosRangeDistinctIndex + 1) - $__custosRangeDistinctPrefix($__custosRangeDistinctTree, $__custosRangeDistinctRequest[0]);
}
}
}
return $__custosRangeDistinctResult;
}
