<?php function uniqueValues(array $values) {
$__custosDeduplicationSeen = array();
$__custosDeduplicationResult = array();
foreach ($values as $__custosDeduplicationKey => $__custosDeduplicationValue) {
if ((!\is_int($__custosDeduplicationValue) && !\is_string($__custosDeduplicationValue)) || \ReflectionReference::fromArrayElement($values, $__custosDeduplicationKey) !== null) {unset($__custosDeduplicationSeen,$__custosDeduplicationResult,$__custosDeduplicationKey,$__custosDeduplicationValue,$__custosDeduplicationIndex); $result=[]; foreach($values as $value) { if(!in_array($value,$result,true)) { $result[]=$value; } } return $result; }
$__custosDeduplicationIndex = (\is_int($__custosDeduplicationValue) ? 'i:' : 's:') . $__custosDeduplicationValue;
if (!isset($__custosDeduplicationSeen[$__custosDeduplicationIndex])) {$__custosDeduplicationSeen[$__custosDeduplicationIndex] = true; $__custosDeduplicationResult[] = $__custosDeduplicationValue;}
}
return $__custosDeduplicationResult;
}
