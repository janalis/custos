<?php function overlaps(array $xs, array $ys) {
if (!\is_array($xs) || !\is_array($ys)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $x) { if(in_array($x,$ys,true)) {return true;} } return false; }
$__custosComplexitySeen = array();
foreach ($ys as $__custosComplexityValue) {
if (!\is_int($__custosComplexityValue) && !\is_string($__custosComplexityValue)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $x) { if(in_array($x,$ys,true)) {return true;} } return false; }
$__custosComplexityKey = (\is_int($__custosComplexityValue) ? 'i:' : 's:') . $__custosComplexityValue;
$__custosComplexitySeen[$__custosComplexityKey] = true;
}
foreach ($xs as $__custosComplexityValue) {
if (!\is_int($__custosComplexityValue) && !\is_string($__custosComplexityValue)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); foreach($xs as $x) { if(in_array($x,$ys,true)) {return true;} } return false; }
$__custosComplexityKey = (\is_int($__custosComplexityValue) ? 'i:' : 's:') . $__custosComplexityValue;
if (isset($__custosComplexitySeen[$__custosComplexityKey])) {return true;}
}
return false;
}
