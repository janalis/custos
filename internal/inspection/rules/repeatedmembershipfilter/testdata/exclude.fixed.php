<?php function filtered(array $left,array $right) {
foreach ($left as $__custosMembershipFilterKey => $__custosMembershipFilterValue) {
if ((!\is_int($__custosMembershipFilterValue) && !\is_string($__custosMembershipFilterValue)) || \ReflectionReference::fromArrayElement($left, $__custosMembershipFilterKey) !== null) {unset($__custosMembershipFilterSeen,$__custosMembershipFilterResult,$__custosMembershipFilterKey,$__custosMembershipFilterValue,$__custosMembershipFilterHash); $result=[]; foreach($left as $value) { if(!in_array($value,$right,true)) { $result[]=$value; } } return $result; }
}
$__custosMembershipFilterSeen = array();
foreach ($right as $__custosMembershipFilterKey => $__custosMembershipFilterValue) {
if ((!\is_int($__custosMembershipFilterValue) && !\is_string($__custosMembershipFilterValue)) || \ReflectionReference::fromArrayElement($right, $__custosMembershipFilterKey) !== null) {unset($__custosMembershipFilterSeen,$__custosMembershipFilterResult,$__custosMembershipFilterKey,$__custosMembershipFilterValue,$__custosMembershipFilterHash); $result=[]; foreach($left as $value) { if(!in_array($value,$right,true)) { $result[]=$value; } } return $result; }
$__custosMembershipFilterHash = (\is_int($__custosMembershipFilterValue) ? 'i:' : 's:') . $__custosMembershipFilterValue;
$__custosMembershipFilterSeen[$__custosMembershipFilterHash] = true;
}
$__custosMembershipFilterResult = array();
foreach ($left as $__custosMembershipFilterValue) {
$__custosMembershipFilterHash = (\is_int($__custosMembershipFilterValue) ? 'i:' : 's:') . $__custosMembershipFilterValue;
if (!isset($__custosMembershipFilterSeen[$__custosMembershipFilterHash])) {$__custosMembershipFilterResult[] = $__custosMembershipFilterValue;}
}
return $__custosMembershipFilterResult;
}
