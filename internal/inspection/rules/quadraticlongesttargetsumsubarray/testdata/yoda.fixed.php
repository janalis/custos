<?php
function longestTargetSum(array $values, int $target) {
$__custosTargetLength60_0Count = \count($values);
$__custosTargetLength60_0Half = \intdiv(\PHP_INT_MAX, 2);
$__custosTargetLength60_0Bound = $__custosTargetLength60_0Count === 0 ? $__custosTargetLength60_0Half : \intdiv($__custosTargetLength60_0Half, $__custosTargetLength60_0Count);
$__custosTargetLength60_0Ok = $__custosTargetLength60_0Count <= $__custosTargetLength60_0Half && $target >= -$__custosTargetLength60_0Half && $target <= $__custosTargetLength60_0Half;$__custosTargetLength60_0Ordinal = 0;
if ($__custosTargetLength60_0Ok) {
foreach ($values as $__custosTargetLength60_0Key => $__custosTargetLength60_0Value) {
if ($__custosTargetLength60_0Key !== $__custosTargetLength60_0Ordinal || !\is_int($__custosTargetLength60_0Value) || $__custosTargetLength60_0Value < -$__custosTargetLength60_0Bound || $__custosTargetLength60_0Value > $__custosTargetLength60_0Bound || \ReflectionReference::fromArrayElement($values, $__custosTargetLength60_0Key) !== null) {$__custosTargetLength60_0Ok = false;break;}$__custosTargetLength60_0Ordinal++;
}
unset($__custosTargetLength60_0Key,$__custosTargetLength60_0Value);
}
if ($__custosTargetLength60_0Ok) {
$__custosTargetLength60_0Seen = array(0 => -1);$__custosTargetLength60_0Prefix = 0;$best = 0;
for ($__custosTargetLength60_0Position = 0; $__custosTargetLength60_0Position < $__custosTargetLength60_0Count; $__custosTargetLength60_0Position++) {
$__custosTargetLength60_0Prefix += $values[$__custosTargetLength60_0Position];
$__custosTargetLength60_0Needed = $__custosTargetLength60_0Prefix - $target;
if (isset($__custosTargetLength60_0Seen[$__custosTargetLength60_0Needed])) {
$__custosTargetLength60_0Length = $__custosTargetLength60_0Position - $__custosTargetLength60_0Seen[$__custosTargetLength60_0Needed];if ($__custosTargetLength60_0Length > $best) {$best = $__custosTargetLength60_0Length;}
}
if (!isset($__custosTargetLength60_0Seen[$__custosTargetLength60_0Prefix])) {$__custosTargetLength60_0Seen[$__custosTargetLength60_0Prefix] = $__custosTargetLength60_0Position;}
}
unset($__custosTargetLength60_0Count, $__custosTargetLength60_0Bound, $__custosTargetLength60_0Ordinal, $__custosTargetLength60_0Key, $__custosTargetLength60_0Value, $__custosTargetLength60_0Ok, $__custosTargetLength60_0Seen, $__custosTargetLength60_0Prefix, $__custosTargetLength60_0Position, $__custosTargetLength60_0Length, $__custosTargetLength60_0Half, $__custosTargetLength60_0Needed);
return $best;
}
unset($__custosTargetLength60_0Count, $__custosTargetLength60_0Bound, $__custosTargetLength60_0Ordinal, $__custosTargetLength60_0Key, $__custosTargetLength60_0Value, $__custosTargetLength60_0Ok, $__custosTargetLength60_0Seen, $__custosTargetLength60_0Prefix, $__custosTargetLength60_0Position, $__custosTargetLength60_0Length, $__custosTargetLength60_0Half, $__custosTargetLength60_0Needed);

    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if ($target === $sum && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }
    return $best;

}

function looseTargetSum(array $values, int $target) {
    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if ($target == $sum && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }
    return $best;
}

function bestTargetSum(array $values, int $target) {
    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if ($target === $best && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }
    return $best;
}
