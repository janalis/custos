<?php
function minimumSum(array $values) {
$__custosMinimumSum41_0Count = \count($values);$__custosMinimumSum41_0Ok = $__custosMinimumSum41_0Count < \PHP_INT_MAX;$__custosMinimumSum41_0Triangles = 0;
if ($__custosMinimumSum41_0Ok) {
$__custosMinimumSum41_0A = $__custosMinimumSum41_0Count;$__custosMinimumSum41_0B = $__custosMinimumSum41_0Count + 1;
if ($__custosMinimumSum41_0A % 2 === 0) {$__custosMinimumSum41_0A = \intdiv($__custosMinimumSum41_0A, 2);} else {$__custosMinimumSum41_0B = \intdiv($__custosMinimumSum41_0B, 2);}
if ($__custosMinimumSum41_0A > \intdiv(\PHP_INT_MAX, $__custosMinimumSum41_0B)) {$__custosMinimumSum41_0Ok = false;} else {$__custosMinimumSum41_0Triangles = $__custosMinimumSum41_0A * $__custosMinimumSum41_0B;}
}
$__custosMinimumSum41_0Bound = $__custosMinimumSum41_0Triangles === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, $__custosMinimumSum41_0Triangles);$__custosMinimumSum41_0Ordinal = 0;
if ($__custosMinimumSum41_0Ok) {
foreach ($values as $__custosMinimumSum41_0Key => $__custosMinimumSum41_0Value) {
if ($__custosMinimumSum41_0Key !== $__custosMinimumSum41_0Ordinal || !\is_int($__custosMinimumSum41_0Value) || $__custosMinimumSum41_0Value < 0 || $__custosMinimumSum41_0Value > $__custosMinimumSum41_0Bound || \ReflectionReference::fromArrayElement($values, $__custosMinimumSum41_0Key) !== null) {$__custosMinimumSum41_0Ok = false;break;}$__custosMinimumSum41_0Ordinal++;
}
unset($__custosMinimumSum41_0Key,$__custosMinimumSum41_0Value);
}
if ($__custosMinimumSum41_0Ok) {
$__custosMinimumSum41_0Stack = array();$__custosMinimumSum41_0Top = 0;$total = 0;
for ($__custosMinimumSum41_0Position = 0; $__custosMinimumSum41_0Position < $__custosMinimumSum41_0Count; $__custosMinimumSum41_0Position++) {
while ($__custosMinimumSum41_0Top > 0 && $values[$__custosMinimumSum41_0Stack[$__custosMinimumSum41_0Top - 1]] >= $values[$__custosMinimumSum41_0Position]) {
$__custosMinimumSum41_0Top--;$__custosMinimumSum41_0At = $__custosMinimumSum41_0Stack[$__custosMinimumSum41_0Top];$__custosMinimumSum41_0Previous = $__custosMinimumSum41_0Top === 0 ? -1 : $__custosMinimumSum41_0Stack[$__custosMinimumSum41_0Top - 1];
$__custosMinimumSum41_0Left = $__custosMinimumSum41_0At - $__custosMinimumSum41_0Previous;$__custosMinimumSum41_0Right = $__custosMinimumSum41_0Position - $__custosMinimumSum41_0At;$total += $values[$__custosMinimumSum41_0At] * $__custosMinimumSum41_0Left * $__custosMinimumSum41_0Right;unset($__custosMinimumSum41_0Stack[$__custosMinimumSum41_0Top]);
}
$__custosMinimumSum41_0Stack[$__custosMinimumSum41_0Top] = $__custosMinimumSum41_0Position;$__custosMinimumSum41_0Top++;
}
while ($__custosMinimumSum41_0Top > 0) {
$__custosMinimumSum41_0Top--;$__custosMinimumSum41_0At = $__custosMinimumSum41_0Stack[$__custosMinimumSum41_0Top];$__custosMinimumSum41_0Previous = $__custosMinimumSum41_0Top === 0 ? -1 : $__custosMinimumSum41_0Stack[$__custosMinimumSum41_0Top - 1];
$__custosMinimumSum41_0Left = $__custosMinimumSum41_0At - $__custosMinimumSum41_0Previous;$__custosMinimumSum41_0Right = $__custosMinimumSum41_0Count - $__custosMinimumSum41_0At;$total += $values[$__custosMinimumSum41_0At] * $__custosMinimumSum41_0Left * $__custosMinimumSum41_0Right;unset($__custosMinimumSum41_0Stack[$__custosMinimumSum41_0Top]);
}
unset($__custosMinimumSum41_0Count, $__custosMinimumSum41_0A, $__custosMinimumSum41_0B, $__custosMinimumSum41_0Triangles, $__custosMinimumSum41_0Bound, $__custosMinimumSum41_0Ordinal, $__custosMinimumSum41_0Key, $__custosMinimumSum41_0Value, $__custosMinimumSum41_0Ok, $__custosMinimumSum41_0Stack, $__custosMinimumSum41_0Top, $__custosMinimumSum41_0Position, $__custosMinimumSum41_0At, $__custosMinimumSum41_0Previous, $__custosMinimumSum41_0Left, $__custosMinimumSum41_0Right);
return $total;
}
unset($__custosMinimumSum41_0Count, $__custosMinimumSum41_0A, $__custosMinimumSum41_0B, $__custosMinimumSum41_0Triangles, $__custosMinimumSum41_0Bound, $__custosMinimumSum41_0Ordinal, $__custosMinimumSum41_0Key, $__custosMinimumSum41_0Value, $__custosMinimumSum41_0Ok, $__custosMinimumSum41_0Stack, $__custosMinimumSum41_0Top, $__custosMinimumSum41_0Position, $__custosMinimumSum41_0At, $__custosMinimumSum41_0Previous, $__custosMinimumSum41_0Left, $__custosMinimumSum41_0Right);

    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; $start++) {
        $minimum = PHP_INT_MAX;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            $total += $minimum;
        }
    }
    return $total;

}
