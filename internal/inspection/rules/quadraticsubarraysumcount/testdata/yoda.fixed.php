<?php
function countSums(array $values, int $target) {
$__custosSumCount53_0Count = \count($values);
$__custosSumCount53_0Half = \intdiv(\PHP_INT_MAX, 2);
$__custosSumCount53_0Ok = $__custosSumCount53_0Count <= $__custosSumCount53_0Half && $target >= -$__custosSumCount53_0Half && $target <= $__custosSumCount53_0Half;
if ($__custosSumCount53_0Ok) {
    $__custosSumCount53_0A = $__custosSumCount53_0Count;
    $__custosSumCount53_0B = $__custosSumCount53_0Count + 1;
    if ($__custosSumCount53_0A % 2 === 0) {$__custosSumCount53_0A = \intdiv($__custosSumCount53_0A, 2);} else {$__custosSumCount53_0B = \intdiv($__custosSumCount53_0B, 2);}
    if ($__custosSumCount53_0A > \intdiv(\PHP_INT_MAX, $__custosSumCount53_0B)) {$__custosSumCount53_0Ok = false;}
}
$__custosSumCount53_0Bound = $__custosSumCount53_0Count === 0 ? $__custosSumCount53_0Half : \intdiv($__custosSumCount53_0Half, $__custosSumCount53_0Count);
$__custosSumCount53_0Ordinal = 0;
if ($__custosSumCount53_0Ok) {
    foreach ($values as $__custosSumCount53_0Key => $__custosSumCount53_0Value) {
        if ($__custosSumCount53_0Key !== $__custosSumCount53_0Ordinal || !\is_int($__custosSumCount53_0Value) || $__custosSumCount53_0Value < -$__custosSumCount53_0Bound || $__custosSumCount53_0Value > $__custosSumCount53_0Bound || \ReflectionReference::fromArrayElement($values, $__custosSumCount53_0Key) !== null) {$__custosSumCount53_0Ok = false; break;}
        $__custosSumCount53_0Ordinal++;
    }
    unset($__custosSumCount53_0Key, $__custosSumCount53_0Value);
}
if ($__custosSumCount53_0Ok) {
    $__custosSumCount53_0Frequencies = array(0 => 1);
    $__custosSumCount53_0Prefix = 0;
    $answer = 0;
    foreach ($values as $__custosSumCount53_0Value) {
        $__custosSumCount53_0Prefix += $__custosSumCount53_0Value;
        $__custosSumCount53_0Needed = $__custosSumCount53_0Prefix - $target;
        if (isset($__custosSumCount53_0Frequencies[$__custosSumCount53_0Needed])) {$answer += $__custosSumCount53_0Frequencies[$__custosSumCount53_0Needed];}
        if (isset($__custosSumCount53_0Frequencies[$__custosSumCount53_0Prefix])) {$__custosSumCount53_0Frequencies[$__custosSumCount53_0Prefix]++;} else {$__custosSumCount53_0Frequencies[$__custosSumCount53_0Prefix] = 1;}
    }
    unset($__custosSumCount53_0Count, $__custosSumCount53_0Half, $__custosSumCount53_0A, $__custosSumCount53_0B, $__custosSumCount53_0Bound, $__custosSumCount53_0Ordinal, $__custosSumCount53_0Key, $__custosSumCount53_0Value, $__custosSumCount53_0Ok, $__custosSumCount53_0Frequencies, $__custosSumCount53_0Prefix, $__custosSumCount53_0Needed);
    return $answer;
}
unset($__custosSumCount53_0Count, $__custosSumCount53_0Half, $__custosSumCount53_0A, $__custosSumCount53_0B, $__custosSumCount53_0Bound, $__custosSumCount53_0Ordinal, $__custosSumCount53_0Key, $__custosSumCount53_0Value, $__custosSumCount53_0Ok, $__custosSumCount53_0Frequencies, $__custosSumCount53_0Prefix, $__custosSumCount53_0Needed);

    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($target === $sum) {
                $answer++;
            }
        }
    }
    return $answer;

}

function looseCount(array $values, int $target) {
    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($target == $sum) {
                $answer++;
            }
        }
    }
    return $answer;
}

function answerCount(array $values, int $target) {
    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($target === $answer) {
                $answer++;
            }
        }
    }
    return $answer;
}
