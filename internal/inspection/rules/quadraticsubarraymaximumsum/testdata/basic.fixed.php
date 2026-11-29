<?php
function maximumSum(array $values) {
$__custosMaximumSum41_0Count = \count($values);$__custosMaximumSum41_0Ok = $__custosMaximumSum41_0Count < \PHP_INT_MAX;$__custosMaximumSum41_0Triangles = 0;
if ($__custosMaximumSum41_0Ok) {
$__custosMaximumSum41_0A = $__custosMaximumSum41_0Count;$__custosMaximumSum41_0B = $__custosMaximumSum41_0Count + 1;
if ($__custosMaximumSum41_0A % 2 === 0) {$__custosMaximumSum41_0A = \intdiv($__custosMaximumSum41_0A, 2);} else {$__custosMaximumSum41_0B = \intdiv($__custosMaximumSum41_0B, 2);}
if ($__custosMaximumSum41_0A > \intdiv(\PHP_INT_MAX, $__custosMaximumSum41_0B)) {$__custosMaximumSum41_0Ok = false;} else {$__custosMaximumSum41_0Triangles = $__custosMaximumSum41_0A * $__custosMaximumSum41_0B;}
}
$__custosMaximumSum41_0Bound = $__custosMaximumSum41_0Triangles === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, $__custosMaximumSum41_0Triangles);$__custosMaximumSum41_0Ordinal = 0;
if ($__custosMaximumSum41_0Ok) {
foreach ($values as $__custosMaximumSum41_0Key => $__custosMaximumSum41_0Value) {
if ($__custosMaximumSum41_0Key !== $__custosMaximumSum41_0Ordinal || !\is_int($__custosMaximumSum41_0Value) || $__custosMaximumSum41_0Value < 0 || $__custosMaximumSum41_0Value > $__custosMaximumSum41_0Bound || \ReflectionReference::fromArrayElement($values, $__custosMaximumSum41_0Key) !== null) {$__custosMaximumSum41_0Ok = false;break;}$__custosMaximumSum41_0Ordinal++;
}
unset($__custosMaximumSum41_0Key,$__custosMaximumSum41_0Value);
}
if ($__custosMaximumSum41_0Ok) {
$__custosMaximumSum41_0Stack = array();$__custosMaximumSum41_0Top = 0;$total = 0;
for ($__custosMaximumSum41_0Position = 0; $__custosMaximumSum41_0Position < $__custosMaximumSum41_0Count; $__custosMaximumSum41_0Position++) {
while ($__custosMaximumSum41_0Top > 0 && $values[$__custosMaximumSum41_0Stack[$__custosMaximumSum41_0Top - 1]] <= $values[$__custosMaximumSum41_0Position]) {
$__custosMaximumSum41_0Top--;$__custosMaximumSum41_0At = $__custosMaximumSum41_0Stack[$__custosMaximumSum41_0Top];$__custosMaximumSum41_0Previous = $__custosMaximumSum41_0Top === 0 ? -1 : $__custosMaximumSum41_0Stack[$__custosMaximumSum41_0Top - 1];
$__custosMaximumSum41_0Left = $__custosMaximumSum41_0At - $__custosMaximumSum41_0Previous;$__custosMaximumSum41_0Right = $__custosMaximumSum41_0Position - $__custosMaximumSum41_0At;$total += $values[$__custosMaximumSum41_0At] * $__custosMaximumSum41_0Left * $__custosMaximumSum41_0Right;unset($__custosMaximumSum41_0Stack[$__custosMaximumSum41_0Top]);
}
$__custosMaximumSum41_0Stack[$__custosMaximumSum41_0Top] = $__custosMaximumSum41_0Position;$__custosMaximumSum41_0Top++;
}
while ($__custosMaximumSum41_0Top > 0) {
$__custosMaximumSum41_0Top--;$__custosMaximumSum41_0At = $__custosMaximumSum41_0Stack[$__custosMaximumSum41_0Top];$__custosMaximumSum41_0Previous = $__custosMaximumSum41_0Top === 0 ? -1 : $__custosMaximumSum41_0Stack[$__custosMaximumSum41_0Top - 1];
$__custosMaximumSum41_0Left = $__custosMaximumSum41_0At - $__custosMaximumSum41_0Previous;$__custosMaximumSum41_0Right = $__custosMaximumSum41_0Count - $__custosMaximumSum41_0At;$total += $values[$__custosMaximumSum41_0At] * $__custosMaximumSum41_0Left * $__custosMaximumSum41_0Right;unset($__custosMaximumSum41_0Stack[$__custosMaximumSum41_0Top]);
}
unset($__custosMaximumSum41_0Count, $__custosMaximumSum41_0A, $__custosMaximumSum41_0B, $__custosMaximumSum41_0Triangles, $__custosMaximumSum41_0Bound, $__custosMaximumSum41_0Ordinal, $__custosMaximumSum41_0Key, $__custosMaximumSum41_0Value, $__custosMaximumSum41_0Ok, $__custosMaximumSum41_0Stack, $__custosMaximumSum41_0Top, $__custosMaximumSum41_0Position, $__custosMaximumSum41_0At, $__custosMaximumSum41_0Previous, $__custosMaximumSum41_0Left, $__custosMaximumSum41_0Right);
return $total;
}
unset($__custosMaximumSum41_0Count, $__custosMaximumSum41_0A, $__custosMaximumSum41_0B, $__custosMaximumSum41_0Triangles, $__custosMaximumSum41_0Bound, $__custosMaximumSum41_0Ordinal, $__custosMaximumSum41_0Key, $__custosMaximumSum41_0Value, $__custosMaximumSum41_0Ok, $__custosMaximumSum41_0Stack, $__custosMaximumSum41_0Top, $__custosMaximumSum41_0Position, $__custosMaximumSum41_0At, $__custosMaximumSum41_0Previous, $__custosMaximumSum41_0Left, $__custosMaximumSum41_0Right);

    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; $start++) {
        $maximum = 0;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total += $maximum;
        }
    }
    return $total;

}
