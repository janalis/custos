<?php
function countXors(array $values, int $target) {
$__custosXorCount53_0Count = \count($values);
$__custosXorCount53_0Ok = $__custosXorCount53_0Count < \PHP_INT_MAX;
if ($__custosXorCount53_0Ok) {
    $__custosXorCount53_0A = $__custosXorCount53_0Count;
    $__custosXorCount53_0B = $__custosXorCount53_0Count + 1;
    if ($__custosXorCount53_0A % 2 === 0) {$__custosXorCount53_0A = \intdiv($__custosXorCount53_0A, 2);} else {$__custosXorCount53_0B = \intdiv($__custosXorCount53_0B, 2);}
    if ($__custosXorCount53_0A > \intdiv(\PHP_INT_MAX, $__custosXorCount53_0B)) {$__custosXorCount53_0Ok = false;}
}
$__custosXorCount53_0Ordinal = 0;
if ($__custosXorCount53_0Ok) {
    foreach ($values as $__custosXorCount53_0Key => $__custosXorCount53_0Value) {
        if ($__custosXorCount53_0Key !== $__custosXorCount53_0Ordinal || !\is_int($__custosXorCount53_0Value) || \ReflectionReference::fromArrayElement($values, $__custosXorCount53_0Key) !== null) {$__custosXorCount53_0Ok = false; break;}
        $__custosXorCount53_0Ordinal++;
    }
    unset($__custosXorCount53_0Key, $__custosXorCount53_0Value);
}
if ($__custosXorCount53_0Ok) {
    $__custosXorCount53_0Frequencies = array(0 => 1);
    $__custosXorCount53_0Prefix = 0;
    $answer = 0;
    foreach ($values as $__custosXorCount53_0Value) {
        $__custosXorCount53_0Prefix ^= $__custosXorCount53_0Value;
        $__custosXorCount53_0Needed = $__custosXorCount53_0Prefix ^ $target;
        if (isset($__custosXorCount53_0Frequencies[$__custosXorCount53_0Needed])) {$answer += $__custosXorCount53_0Frequencies[$__custosXorCount53_0Needed];}
        if (isset($__custosXorCount53_0Frequencies[$__custosXorCount53_0Prefix])) {$__custosXorCount53_0Frequencies[$__custosXorCount53_0Prefix]++;} else {$__custosXorCount53_0Frequencies[$__custosXorCount53_0Prefix] = 1;}
    }
    unset($__custosXorCount53_0Count, $__custosXorCount53_0A, $__custosXorCount53_0B, $__custosXorCount53_0Ordinal, $__custosXorCount53_0Key, $__custosXorCount53_0Value, $__custosXorCount53_0Ok, $__custosXorCount53_0Frequencies, $__custosXorCount53_0Prefix, $__custosXorCount53_0Needed);
    return $answer;
}
unset($__custosXorCount53_0Count, $__custosXorCount53_0A, $__custosXorCount53_0B, $__custosXorCount53_0Ordinal, $__custosXorCount53_0Key, $__custosXorCount53_0Value, $__custosXorCount53_0Ok, $__custosXorCount53_0Frequencies, $__custosXorCount53_0Prefix, $__custosXorCount53_0Needed);

    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum ^= $values[$j];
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
            $sum ^= $values[$j];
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
            $sum ^= $values[$j];
            if ($target === $answer) {
                $answer++;
            }
        }
    }
    return $answer;
}
