<?php
function rangeSum(array $values) {
$__custosRangeSum39_0Count = \count($values);$__custosRangeSum39_0Ok = $__custosRangeSum39_0Count < \PHP_INT_MAX;$__custosRangeSum39_0Triangles = 0;
if ($__custosRangeSum39_0Ok) {
$__custosRangeSum39_0A = $__custosRangeSum39_0Count;$__custosRangeSum39_0B = $__custosRangeSum39_0Count + 1;
if ($__custosRangeSum39_0A % 2 === 0) {$__custosRangeSum39_0A = \intdiv($__custosRangeSum39_0A, 2);} else {$__custosRangeSum39_0B = \intdiv($__custosRangeSum39_0B, 2);}
if ($__custosRangeSum39_0A > \intdiv(\PHP_INT_MAX, $__custosRangeSum39_0B)) {$__custosRangeSum39_0Ok = false;} else {$__custosRangeSum39_0Triangles = $__custosRangeSum39_0A * $__custosRangeSum39_0B;}
}
$__custosRangeSum39_0Bound = $__custosRangeSum39_0Triangles === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, $__custosRangeSum39_0Triangles);$__custosRangeSum39_0Ordinal = 0;
if ($__custosRangeSum39_0Ok) {
foreach ($values as $__custosRangeSum39_0Key => $__custosRangeSum39_0Value) {
if ($__custosRangeSum39_0Key !== $__custosRangeSum39_0Ordinal || !\is_int($__custosRangeSum39_0Value) || $__custosRangeSum39_0Value < 0 || $__custosRangeSum39_0Value > $__custosRangeSum39_0Bound || \ReflectionReference::fromArrayElement($values, $__custosRangeSum39_0Key) !== null) {$__custosRangeSum39_0Ok = false;break;}$__custosRangeSum39_0Ordinal++;
}
unset($__custosRangeSum39_0Key,$__custosRangeSum39_0Value);
}
if ($__custosRangeSum39_0Ok) {
$__custosRangeSum39_0Stack = array();$__custosRangeSum39_0Top = 0;$__custosRangeSum39_0MaxTotal = 0;
for ($__custosRangeSum39_0Position = 0; $__custosRangeSum39_0Position < $__custosRangeSum39_0Count; $__custosRangeSum39_0Position++) {
while ($__custosRangeSum39_0Top > 0 && $values[$__custosRangeSum39_0Stack[$__custosRangeSum39_0Top - 1]] <= $values[$__custosRangeSum39_0Position]) {
$__custosRangeSum39_0Top--;$__custosRangeSum39_0At = $__custosRangeSum39_0Stack[$__custosRangeSum39_0Top];$__custosRangeSum39_0Previous = $__custosRangeSum39_0Top === 0 ? -1 : $__custosRangeSum39_0Stack[$__custosRangeSum39_0Top - 1];
$__custosRangeSum39_0Left = $__custosRangeSum39_0At - $__custosRangeSum39_0Previous;$__custosRangeSum39_0Right = $__custosRangeSum39_0Position - $__custosRangeSum39_0At;$__custosRangeSum39_0MaxTotal += $values[$__custosRangeSum39_0At] * $__custosRangeSum39_0Left * $__custosRangeSum39_0Right;unset($__custosRangeSum39_0Stack[$__custosRangeSum39_0Top]);
}
$__custosRangeSum39_0Stack[$__custosRangeSum39_0Top] = $__custosRangeSum39_0Position;$__custosRangeSum39_0Top++;
}
while ($__custosRangeSum39_0Top > 0) {
$__custosRangeSum39_0Top--;$__custosRangeSum39_0At = $__custosRangeSum39_0Stack[$__custosRangeSum39_0Top];$__custosRangeSum39_0Previous = $__custosRangeSum39_0Top === 0 ? -1 : $__custosRangeSum39_0Stack[$__custosRangeSum39_0Top - 1];
$__custosRangeSum39_0Left = $__custosRangeSum39_0At - $__custosRangeSum39_0Previous;$__custosRangeSum39_0Right = $__custosRangeSum39_0Count - $__custosRangeSum39_0At;$__custosRangeSum39_0MaxTotal += $values[$__custosRangeSum39_0At] * $__custosRangeSum39_0Left * $__custosRangeSum39_0Right;unset($__custosRangeSum39_0Stack[$__custosRangeSum39_0Top]);
}
$__custosRangeSum39_0Stack = array();$__custosRangeSum39_0Top = 0;$__custosRangeSum39_0MinTotal = 0;
for ($__custosRangeSum39_0Position = 0; $__custosRangeSum39_0Position < $__custosRangeSum39_0Count; $__custosRangeSum39_0Position++) {
while ($__custosRangeSum39_0Top > 0 && $values[$__custosRangeSum39_0Stack[$__custosRangeSum39_0Top - 1]] >= $values[$__custosRangeSum39_0Position]) {
$__custosRangeSum39_0Top--;$__custosRangeSum39_0At = $__custosRangeSum39_0Stack[$__custosRangeSum39_0Top];$__custosRangeSum39_0Previous = $__custosRangeSum39_0Top === 0 ? -1 : $__custosRangeSum39_0Stack[$__custosRangeSum39_0Top - 1];
$__custosRangeSum39_0Left = $__custosRangeSum39_0At - $__custosRangeSum39_0Previous;$__custosRangeSum39_0Right = $__custosRangeSum39_0Position - $__custosRangeSum39_0At;$__custosRangeSum39_0MinTotal += $values[$__custosRangeSum39_0At] * $__custosRangeSum39_0Left * $__custosRangeSum39_0Right;unset($__custosRangeSum39_0Stack[$__custosRangeSum39_0Top]);
}
$__custosRangeSum39_0Stack[$__custosRangeSum39_0Top] = $__custosRangeSum39_0Position;$__custosRangeSum39_0Top++;
}
while ($__custosRangeSum39_0Top > 0) {
$__custosRangeSum39_0Top--;$__custosRangeSum39_0At = $__custosRangeSum39_0Stack[$__custosRangeSum39_0Top];$__custosRangeSum39_0Previous = $__custosRangeSum39_0Top === 0 ? -1 : $__custosRangeSum39_0Stack[$__custosRangeSum39_0Top - 1];
$__custosRangeSum39_0Left = $__custosRangeSum39_0At - $__custosRangeSum39_0Previous;$__custosRangeSum39_0Right = $__custosRangeSum39_0Count - $__custosRangeSum39_0At;$__custosRangeSum39_0MinTotal += $values[$__custosRangeSum39_0At] * $__custosRangeSum39_0Left * $__custosRangeSum39_0Right;unset($__custosRangeSum39_0Stack[$__custosRangeSum39_0Top]);
}
$total = $__custosRangeSum39_0MaxTotal - $__custosRangeSum39_0MinTotal;
unset($__custosRangeSum39_0Count, $__custosRangeSum39_0A, $__custosRangeSum39_0B, $__custosRangeSum39_0Triangles, $__custosRangeSum39_0Bound, $__custosRangeSum39_0Ordinal, $__custosRangeSum39_0Key, $__custosRangeSum39_0Value, $__custosRangeSum39_0Ok, $__custosRangeSum39_0Stack, $__custosRangeSum39_0Top, $__custosRangeSum39_0Position, $__custosRangeSum39_0At, $__custosRangeSum39_0Previous, $__custosRangeSum39_0Left, $__custosRangeSum39_0Right, $__custosRangeSum39_0MaxTotal, $__custosRangeSum39_0MinTotal);
return $total;
}
unset($__custosRangeSum39_0Count, $__custosRangeSum39_0A, $__custosRangeSum39_0B, $__custosRangeSum39_0Triangles, $__custosRangeSum39_0Bound, $__custosRangeSum39_0Ordinal, $__custosRangeSum39_0Key, $__custosRangeSum39_0Value, $__custosRangeSum39_0Ok, $__custosRangeSum39_0Stack, $__custosRangeSum39_0Top, $__custosRangeSum39_0Position, $__custosRangeSum39_0At, $__custosRangeSum39_0Previous, $__custosRangeSum39_0Left, $__custosRangeSum39_0Right, $__custosRangeSum39_0MaxTotal, $__custosRangeSum39_0MinTotal);

    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; $start++) {
        $minimum = PHP_INT_MAX;
        $maximum = 0;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total += $maximum - $minimum;
        }
    }
    return $total;

}
