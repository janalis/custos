<?php function matchingPairs(array $left,array $right) {
foreach ($left as $__custosNestedPairsKey => $__custosNestedPairsValue) {if ((!\is_int($__custosNestedPairsValue) && !\is_string($__custosNestedPairsValue)) || \ReflectionReference::fromArrayElement($left, $__custosNestedPairsKey) !== null) {unset($__custosNestedPairsCounts,$__custosNestedPairsKey,$__custosNestedPairsValue,$__custosNestedPairsHash,$__custosNestedPairsPrior,$__custosNestedPairsTotal); $total=0; foreach($left as $a) { foreach($right as $b) { if($b===$a) { $total++; } } } return $total; }}
foreach ($right as $__custosNestedPairsKey => $__custosNestedPairsValue) {if ((!\is_int($__custosNestedPairsValue) && !\is_string($__custosNestedPairsValue)) || \ReflectionReference::fromArrayElement($right, $__custosNestedPairsKey) !== null) {unset($__custosNestedPairsCounts,$__custosNestedPairsKey,$__custosNestedPairsValue,$__custosNestedPairsHash,$__custosNestedPairsPrior,$__custosNestedPairsTotal); $total=0; foreach($left as $a) { foreach($right as $b) { if($b===$a) { $total++; } } } return $total; }}
$__custosNestedPairsCounts = array();
foreach ($right as $__custosNestedPairsValue) {
$__custosNestedPairsHash = (\is_int($__custosNestedPairsValue) ? 'i:' : 's:') . $__custosNestedPairsValue;
$__custosNestedPairsCounts[$__custosNestedPairsHash] = isset($__custosNestedPairsCounts[$__custosNestedPairsHash]) ? $__custosNestedPairsCounts[$__custosNestedPairsHash] + 1 : 1;
}
$__custosNestedPairsTotal = 0;
foreach ($left as $__custosNestedPairsValue) {
$__custosNestedPairsHash = (\is_int($__custosNestedPairsValue) ? 'i:' : 's:') . $__custosNestedPairsValue;
$__custosNestedPairsPrior = isset($__custosNestedPairsCounts[$__custosNestedPairsHash]) ? $__custosNestedPairsCounts[$__custosNestedPairsHash] : 0;
if ($__custosNestedPairsPrior > \PHP_INT_MAX - $__custosNestedPairsTotal) {unset($__custosNestedPairsCounts,$__custosNestedPairsKey,$__custosNestedPairsValue,$__custosNestedPairsHash,$__custosNestedPairsPrior,$__custosNestedPairsTotal); $total=0; foreach($left as $a) { foreach($right as $b) { if($b===$a) { $total++; } } } return $total; }
$__custosNestedPairsTotal += $__custosNestedPairsPrior;
}
return $__custosNestedPairsTotal;
}
function looseMirroredPairs(array $left, array $right) { $total = 0; foreach ($left as $a) { foreach ($right as $b) { if ($b == $a) { $total++; } } } return $total; }
function selfMirroredPairs(array $left, array $right) { $total = 0; foreach ($left as $a) { foreach ($right as $b) { if ($b === $b) { $total++; } } } return $total; }
