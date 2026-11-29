<?php
function drain(array $items) {
foreach ($items as $__custosDrainKey => $__custosDrainValue) {
if ((!\is_scalar($__custosDrainValue) && $__custosDrainValue !== null) || \ReflectionReference::fromArrayElement($items, $__custosDrainKey) !== null) {unset($__custosDrainKey,$__custosDrainValue,$__custosDrainResult);
    $result = [];
    while (!empty($items)) {
        $result[] = array_shift($items);
    }
    return $result;
}
}
unset($__custosDrainKey, $__custosDrainValue);
$__custosDrainResult = \array_values($items);
\reset($__custosDrainResult);
return $__custosDrainResult;
}
