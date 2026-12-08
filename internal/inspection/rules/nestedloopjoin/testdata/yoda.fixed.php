<?php function pairs(array $xs, array $ys) {
if (!\is_array($xs) || !\is_array($ys)) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($y['ref']===$x['id']) { $out[]=[$x,$y]; } } } return $out; }
$__custosComplexityBuckets = array();
foreach ($ys as $__custosComplexityRow) {
if (!\is_array($__custosComplexityRow) || !\array_key_exists('ref', $__custosComplexityRow) || (!\is_int($__custosComplexityRow['ref']) && !\is_string($__custosComplexityRow['ref']))) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($y['ref']===$x['id']) { $out[]=[$x,$y]; } } } return $out; }
foreach ($__custosComplexityRow as $__custosComplexityField) { if (!\is_scalar($__custosComplexityField) && $__custosComplexityField !== null) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($y['ref']===$x['id']) { $out[]=[$x,$y]; } } } return $out; } }
$__custosComplexityKey = (\is_int($__custosComplexityRow['ref']) ? 'i:' : 's:') . $__custosComplexityRow['ref'];
$__custosComplexityBuckets[$__custosComplexityKey][] = $__custosComplexityRow;
}
$__custosComplexityResult = array();
foreach ($xs as $__custosComplexityLeft) {
if (!\is_array($__custosComplexityLeft) || !\array_key_exists('id', $__custosComplexityLeft) || (!\is_int($__custosComplexityLeft['id']) && !\is_string($__custosComplexityLeft['id']))) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($y['ref']===$x['id']) { $out[]=[$x,$y]; } } } return $out; }
foreach ($__custosComplexityLeft as $__custosComplexityField) { if (!\is_scalar($__custosComplexityField) && $__custosComplexityField !== null) {unset($__custosComplexitySeen,$__custosComplexityKey,$__custosComplexityValue,$__custosComplexityBuckets,$__custosComplexityRow,$__custosComplexityResult,$__custosComplexityLeft,$__custosComplexityRight,$__custosComplexityField,$__custosComplexityProbe); $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($y['ref']===$x['id']) { $out[]=[$x,$y]; } } } return $out; } }
$__custosComplexityKey = (\is_int($__custosComplexityLeft['id']) ? 'i:' : 's:') . $__custosComplexityLeft['id'];
if (isset($__custosComplexityBuckets[$__custosComplexityKey])) {foreach ($__custosComplexityBuckets[$__custosComplexityKey] as $__custosComplexityRight) {$__custosComplexityResult[] = array($__custosComplexityLeft, $__custosComplexityRight);}}
}
return $__custosComplexityResult;
}
function loosePairs(array $xs, array $ys) { $out = []; foreach ($xs as $x) { foreach ($ys as $y) { if ($y['ref'] == $x['id']) { $out[] = [$x, $y]; } } } return $out; }
function sameSidePairs(array $xs, array $ys) { $out = []; foreach ($xs as $x) { foreach ($ys as $y) { if ($y['ref'] === $y['id']) { $out[] = [$x, $y]; } } } return $out; }
