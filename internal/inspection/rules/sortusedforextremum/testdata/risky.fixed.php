<?php
function smallest(array $values) {
if ($values === array()) {unset($__custosExtremumKey,$__custosExtremumValue);
    sort($values);
    return $values[0];
}
foreach ($values as $__custosExtremumKey => $__custosExtremumValue) {
if (!\is_int($__custosExtremumValue) || \ReflectionReference::fromArrayElement($values, $__custosExtremumKey) !== null) {unset($__custosExtremumKey,$__custosExtremumValue);
    sort($values);
    return $values[0];
}
}
return \min($values);
}
