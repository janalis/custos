<?php
function longestZeroSum(array $values) {
$__custosZeroLength45_0Count = \count($values);
$__custosZeroLength45_0Bound = $__custosZeroLength45_0Count === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, $__custosZeroLength45_0Count);
$__custosZeroLength45_0Ok = $__custosZeroLength45_0Count < \PHP_INT_MAX;$__custosZeroLength45_0Ordinal = 0;
if ($__custosZeroLength45_0Ok) {
foreach ($values as $__custosZeroLength45_0Key => $__custosZeroLength45_0Value) {
if ($__custosZeroLength45_0Key !== $__custosZeroLength45_0Ordinal || !\is_int($__custosZeroLength45_0Value) || $__custosZeroLength45_0Value < -$__custosZeroLength45_0Bound || $__custosZeroLength45_0Value > $__custosZeroLength45_0Bound || \ReflectionReference::fromArrayElement($values, $__custosZeroLength45_0Key) !== null) {$__custosZeroLength45_0Ok = false;break;}$__custosZeroLength45_0Ordinal++;
}
unset($__custosZeroLength45_0Key,$__custosZeroLength45_0Value);
}
if ($__custosZeroLength45_0Ok) {
$__custosZeroLength45_0Seen = array(0 => -1);$__custosZeroLength45_0Prefix = 0;$best = 0;
for ($__custosZeroLength45_0Position = 0; $__custosZeroLength45_0Position < $__custosZeroLength45_0Count; $__custosZeroLength45_0Position++) {
$__custosZeroLength45_0Prefix += $values[$__custosZeroLength45_0Position];
if (isset($__custosZeroLength45_0Seen[$__custosZeroLength45_0Prefix])) {
$__custosZeroLength45_0Length = $__custosZeroLength45_0Position - $__custosZeroLength45_0Seen[$__custosZeroLength45_0Prefix];if ($__custosZeroLength45_0Length > $best) {$best = $__custosZeroLength45_0Length;}
} else {$__custosZeroLength45_0Seen[$__custosZeroLength45_0Prefix] = $__custosZeroLength45_0Position;}
}
unset($__custosZeroLength45_0Count, $__custosZeroLength45_0Bound, $__custosZeroLength45_0Ordinal, $__custosZeroLength45_0Key, $__custosZeroLength45_0Value, $__custosZeroLength45_0Ok, $__custosZeroLength45_0Seen, $__custosZeroLength45_0Prefix, $__custosZeroLength45_0Position, $__custosZeroLength45_0Length);
return $best;
}
unset($__custosZeroLength45_0Count, $__custosZeroLength45_0Bound, $__custosZeroLength45_0Ordinal, $__custosZeroLength45_0Key, $__custosZeroLength45_0Value, $__custosZeroLength45_0Ok, $__custosZeroLength45_0Seen, $__custosZeroLength45_0Prefix, $__custosZeroLength45_0Position, $__custosZeroLength45_0Length);

    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if (0 === $sum && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }
    return $best;

}
