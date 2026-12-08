<?php function pairs(array $values) {
$__custosEqualPairsCounts = array();
$__custosEqualPairsTotal = 0;
$__custosEqualPairsExpected = 0;
foreach ($values as $__custosEqualPairsKey => $__custosEqualPairsValue) {
if ($__custosEqualPairsKey !== $__custosEqualPairsExpected || (!\is_int($__custosEqualPairsValue) && !\is_string($__custosEqualPairsValue)) || \ReflectionReference::fromArrayElement($values, $__custosEqualPairsKey) !== null) {unset($__custosEqualPairsCounts,$__custosEqualPairsKey,$__custosEqualPairsValue,$__custosEqualPairsExpected,$__custosEqualPairsHash,$__custosEqualPairsPrior,$__custosEqualPairsTotal); $total=0; $n=count($values); for($i=0;$i<$n;$i++) { for($j=$i+1;$j<$n;$j++) { if($values[$j]===$values[$i]) { $total++; } } } return $total; }
$__custosEqualPairsExpected++;
$__custosEqualPairsHash = (\is_int($__custosEqualPairsValue) ? 'i:' : 's:') . $__custosEqualPairsValue;
$__custosEqualPairsPrior = isset($__custosEqualPairsCounts[$__custosEqualPairsHash]) ? $__custosEqualPairsCounts[$__custosEqualPairsHash] : 0;
if ($__custosEqualPairsPrior > \PHP_INT_MAX - $__custosEqualPairsTotal) {unset($__custosEqualPairsCounts,$__custosEqualPairsKey,$__custosEqualPairsValue,$__custosEqualPairsExpected,$__custosEqualPairsHash,$__custosEqualPairsPrior,$__custosEqualPairsTotal); $total=0; $n=count($values); for($i=0;$i<$n;$i++) { for($j=$i+1;$j<$n;$j++) { if($values[$j]===$values[$i]) { $total++; } } } return $total; }
$__custosEqualPairsTotal += $__custosEqualPairsPrior;
$__custosEqualPairsCounts[$__custosEqualPairsHash] = $__custosEqualPairsPrior + 1;
}
return $__custosEqualPairsTotal;
}
function loosePairs(array $values) { $total = 0; $n = count($values); for ($i = 0; $i < $n; $i++) { for ($j = $i + 1; $j < $n; $j++) { if ($values[$j] == $values[$i]) { $total++; } } } return $total; }
function sameCellPairs(array $values) { $total = 0; $n = count($values); for ($i = 0; $i < $n; $i++) { for ($j = $i + 1; $j < $n; $j++) { if ($values[$j] === $values[$j]) { $total++; } } } return $total; }
