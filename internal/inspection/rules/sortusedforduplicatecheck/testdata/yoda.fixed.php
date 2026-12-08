<?php
function duplicates(array $items) {
$__custosDuplicateSeen = array();
$__custosDuplicateDuplicate = false;
foreach ($items as $__custosDuplicateKey => $__custosDuplicateValue) {
if (!\is_int($__custosDuplicateValue) || \ReflectionReference::fromArrayElement($items, $__custosDuplicateKey) !== null) {unset($__custosDuplicateKey,$__custosDuplicateValue,$__custosDuplicateSeen,$__custosDuplicateDuplicate);
    sort($items);
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i - 1] === $items[$i]) {
            return true;
        }
    }
    return false;
}
if (isset($__custosDuplicateSeen[$__custosDuplicateValue])) {$__custosDuplicateDuplicate = true;}
$__custosDuplicateSeen[$__custosDuplicateValue] = true;
}
return $__custosDuplicateDuplicate;
}

function looseDuplicates(array $items) {
    sort($items);
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i - 1] == $items[$i]) {
            return true;
        }
    }
    return false;
}

function previousOnly(array $items) {
    sort($items);
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i - 1] === $items[$i - 1]) {
            return true;
        }
    }
    return false;
}
