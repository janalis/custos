<?php
function maximumSum(array $values) {
$__custosMaximumSum41_0Count = \count($values);
$__custosMaximumSum41_0Bound = $__custosMaximumSum41_0Count === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, $__custosMaximumSum41_0Count);
$__custosMaximumSum41_0Ok = true;
$__custosMaximumSum41_0Ordinal = 0;
foreach ($values as $__custosMaximumSum41_0Key => $__custosMaximumSum41_0Value) {
    if ($__custosMaximumSum41_0Key !== $__custosMaximumSum41_0Ordinal || !\is_int($__custosMaximumSum41_0Value) || $__custosMaximumSum41_0Value < -$__custosMaximumSum41_0Bound || $__custosMaximumSum41_0Value > $__custosMaximumSum41_0Bound || \ReflectionReference::fromArrayElement($values, $__custosMaximumSum41_0Key) !== null) {$__custosMaximumSum41_0Ok = false; break;}
    $__custosMaximumSum41_0Ordinal++;
}
unset($__custosMaximumSum41_0Key, $__custosMaximumSum41_0Value);
if ($__custosMaximumSum41_0Ok) {
    $__custosMaximumSum41_0Current = 0;
    $best = 0;
    foreach ($values as $__custosMaximumSum41_0Value) {
        $__custosMaximumSum41_0Current += $__custosMaximumSum41_0Value;
        if ($__custosMaximumSum41_0Current < 0) {$__custosMaximumSum41_0Current = 0;}
        if ($__custosMaximumSum41_0Current > $best) {$best = $__custosMaximumSum41_0Current;}
    }
    unset($__custosMaximumSum41_0Count, $__custosMaximumSum41_0Bound, $__custosMaximumSum41_0Ordinal, $__custosMaximumSum41_0Key, $__custosMaximumSum41_0Value, $__custosMaximumSum41_0Ok, $__custosMaximumSum41_0Current);
    return $best;
}
unset($__custosMaximumSum41_0Count, $__custosMaximumSum41_0Bound, $__custosMaximumSum41_0Ordinal, $__custosMaximumSum41_0Key, $__custosMaximumSum41_0Value, $__custosMaximumSum41_0Ok, $__custosMaximumSum41_0Current);

    $size = count($values);
    $best = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($sum > $best) {
                $best = $sum;
            }
        }
    }
    return $best;

}
