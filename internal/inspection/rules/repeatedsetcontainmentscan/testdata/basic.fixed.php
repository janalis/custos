<?php
function containsAll(array $needles, array $haystack) {
if ($needles === array()) {return true;}
foreach ($needles as $__custosContainmentKey => $__custosContainmentValue) {
if ((!\is_int($__custosContainmentValue) && !\is_string($__custosContainmentValue)) || \ReflectionReference::fromArrayElement($needles, $__custosContainmentKey) !== null) {unset($__custosContainmentKey,$__custosContainmentValue,$__custosContainmentTypedKey,$__custosContainmentSeen);
    foreach ($needles as $needle) {
        if (!in_array($needle, $haystack, true)) {
            return false;
        }
    }
    return true;
}
}
unset($__custosContainmentKey, $__custosContainmentValue);
$__custosContainmentSeen = array();
foreach ($haystack as $__custosContainmentKey => $__custosContainmentValue) {
if ((!\is_int($__custosContainmentValue) && !\is_string($__custosContainmentValue)) || \ReflectionReference::fromArrayElement($haystack, $__custosContainmentKey) !== null) {unset($__custosContainmentKey,$__custosContainmentValue,$__custosContainmentTypedKey,$__custosContainmentSeen);
    foreach ($needles as $needle) {
        if (!in_array($needle, $haystack, true)) {
            return false;
        }
    }
    return true;
}
$__custosContainmentTypedKey = (\is_int($__custosContainmentValue) ? 'i:' : 's:') . $__custosContainmentValue;
$__custosContainmentSeen[$__custosContainmentTypedKey] = true;
}
unset($__custosContainmentKey, $__custosContainmentValue);
foreach ($needles as $__custosContainmentValue) {
$__custosContainmentTypedKey = (\is_int($__custosContainmentValue) ? 'i:' : 's:') . $__custosContainmentValue;
if (!isset($__custosContainmentSeen[$__custosContainmentTypedKey])) {return false;}
}
return true;
}
