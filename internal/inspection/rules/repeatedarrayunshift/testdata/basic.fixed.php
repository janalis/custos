<?php
function reversed(array $items) {
foreach ($items as $__custosPrependKey => $__custosPrependValue) {
if ((!\is_scalar($__custosPrependValue) && $__custosPrependValue !== null) || \ReflectionReference::fromArrayElement($items, $__custosPrependKey) !== null) {unset($__custosPrependKey,$__custosPrependValue,$__custosPrependResult);
    $result = [];
    foreach ($items as $value) {
        array_unshift($result, $value);
    }
    return $result;
}
}
unset($__custosPrependKey, $__custosPrependValue);
$__custosPrependResult = \array_reverse(\array_values($items));
\reset($__custosPrependResult);
return $__custosPrependResult;
}
