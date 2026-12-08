<?php function ranksMirrored(array $values,array $queries) {
foreach ($values as $__custosFrequencyKey => $__custosFrequencyValue) {if ((!\is_int($__custosFrequencyValue) && !\is_string($__custosFrequencyValue)) || \ReflectionReference::fromArrayElement($values, $__custosFrequencyKey) !== null) {unset($__custosFrequencyCounts,$__custosFrequencyValue,$__custosFrequencyQuery,$__custosFrequencyKey,$__custosFrequencyHash,$__custosFrequencyResult); $result=[]; foreach($queries as $query) { $rank=0; foreach($values as $value) { if($query===$value) { $rank++; } } $result[]=$rank; } return $result; }}
foreach ($queries as $__custosFrequencyKey => $__custosFrequencyQuery) {if ((!\is_int($__custosFrequencyQuery) && !\is_string($__custosFrequencyQuery)) || \ReflectionReference::fromArrayElement($queries, $__custosFrequencyKey) !== null) {unset($__custosFrequencyCounts,$__custosFrequencyValue,$__custosFrequencyQuery,$__custosFrequencyKey,$__custosFrequencyHash,$__custosFrequencyResult); $result=[]; foreach($queries as $query) { $rank=0; foreach($values as $value) { if($query===$value) { $rank++; } } $result[]=$rank; } return $result; }}
$__custosFrequencyCounts = array();
foreach ($values as $__custosFrequencyValue) {
$__custosFrequencyHash = (\is_int($__custosFrequencyValue) ? 'i:' : 's:') . $__custosFrequencyValue;
$__custosFrequencyCounts[$__custosFrequencyHash] = isset($__custosFrequencyCounts[$__custosFrequencyHash]) ? $__custosFrequencyCounts[$__custosFrequencyHash] + 1 : 1;
}
$__custosFrequencyResult = array();
foreach ($queries as $__custosFrequencyQuery) {
$__custosFrequencyHash = (\is_int($__custosFrequencyQuery) ? 'i:' : 's:') . $__custosFrequencyQuery;
$__custosFrequencyResult[] = isset($__custosFrequencyCounts[$__custosFrequencyHash]) ? $__custosFrequencyCounts[$__custosFrequencyHash] : 0;
}
return $__custosFrequencyResult;
}
 function ranksLoose(array $values,array $queries) { $result=[]; foreach($queries as $query) { $rank=0; foreach($values as $value) { if($query==$value) { $rank++; } } $result[]=$rank; } return $result; }
 function ranksUnrelated(array $values,array $queries) { $result=[]; foreach($queries as $query) { $rank=0; foreach($values as $value) { if($values===$value) { $rank++; } } $result[]=$rank; } return $result; }
