<?php
function has_pair(array $values, int $target) {
$__custosTwoSumPosition = 0;
foreach ($values as $__custosTwoSumKey => $__custosTwoSumValue) {
if ($__custosTwoSumKey !== $__custosTwoSumPosition || !\is_int($__custosTwoSumValue) || \ReflectionReference::fromArrayElement($values, $__custosTwoSumKey) !== null) {unset($__custosTwoSumPosition,$__custosTwoSumKey,$__custosTwoSumValue,$__custosTwoSumSeen,$__custosTwoSumComplement);
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($target === $values[$i] + $values[$j]) {
                return true;
            }
        }
    }
    return false;
}
if (($__custosTwoSumValue > 0 && $target < \PHP_INT_MIN + $__custosTwoSumValue) || ($__custosTwoSumValue < 0 && $target > \PHP_INT_MAX + $__custosTwoSumValue)) {unset($__custosTwoSumPosition,$__custosTwoSumKey,$__custosTwoSumValue,$__custosTwoSumSeen,$__custosTwoSumComplement);
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($target === $values[$i] + $values[$j]) {
                return true;
            }
        }
    }
    return false;
}
$__custosTwoSumPosition++;
}
$__custosTwoSumSeen = array();
foreach ($values as $__custosTwoSumValue) {
$__custosTwoSumComplement = $target - $__custosTwoSumValue;
if (isset($__custosTwoSumSeen[$__custosTwoSumComplement])) {return true;}
$__custosTwoSumSeen[$__custosTwoSumValue] = true;
}
return false;
}

function loose_pair(array $values, int $target) {
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($target == $values[$i] + $values[$j]) {
                return true;
            }
        }
    }
    return false;
}

function difference_pair(array $values, int $target) {
    $n = count($values);
    for ($i = 0; $i < $n; $i++) {
        for ($j = $i + 1; $j < $n; $j++) {
            if ($target === $values[$i] - $values[$j]) {
                return true;
            }
        }
    }
    return false;
}
