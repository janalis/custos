<?php
function histogramArea(array $heights) {
$__custosHistogram45_0Count = \count($heights);$__custosHistogram45_0Bound = $__custosHistogram45_0Count === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, $__custosHistogram45_0Count);$__custosHistogram45_0Ordinal = 0;$__custosHistogram45_0Ok = true;
foreach ($heights as $__custosHistogram45_0Key => $__custosHistogram45_0Value) {
if ($__custosHistogram45_0Key !== $__custosHistogram45_0Ordinal || !\is_int($__custosHistogram45_0Value) || $__custosHistogram45_0Value < 0 || $__custosHistogram45_0Value > $__custosHistogram45_0Bound || \ReflectionReference::fromArrayElement($heights, $__custosHistogram45_0Key) !== null) {$__custosHistogram45_0Ok = false;break;}$__custosHistogram45_0Ordinal++;
}
unset($__custosHistogram45_0Key,$__custosHistogram45_0Value);
if ($__custosHistogram45_0Ok) {
$__custosHistogram45_0Stack = array();$__custosHistogram45_0Top = 0;$best = 0;
for ($__custosHistogram45_0Position = 0; $__custosHistogram45_0Position < $__custosHistogram45_0Count; $__custosHistogram45_0Position++) {
while ($__custosHistogram45_0Top > 0 && $heights[$__custosHistogram45_0Stack[$__custosHistogram45_0Top - 1]] > $heights[$__custosHistogram45_0Position]) {
$__custosHistogram45_0Top--;$__custosHistogram45_0At = $__custosHistogram45_0Stack[$__custosHistogram45_0Top];$__custosHistogram45_0Left = $__custosHistogram45_0Top === 0 ? 0 : $__custosHistogram45_0Stack[$__custosHistogram45_0Top - 1] + 1;
$__custosHistogram45_0Width = $__custosHistogram45_0Position - $__custosHistogram45_0Left;$__custosHistogram45_0Area = $heights[$__custosHistogram45_0At] * $__custosHistogram45_0Width;if ($__custosHistogram45_0Area > $best) {$best = $__custosHistogram45_0Area;}unset($__custosHistogram45_0Stack[$__custosHistogram45_0Top]);
}
$__custosHistogram45_0Stack[$__custosHistogram45_0Top] = $__custosHistogram45_0Position;$__custosHistogram45_0Top++;
}
while ($__custosHistogram45_0Top > 0) {
$__custosHistogram45_0Top--;$__custosHistogram45_0At = $__custosHistogram45_0Stack[$__custosHistogram45_0Top];$__custosHistogram45_0Left = $__custosHistogram45_0Top === 0 ? 0 : $__custosHistogram45_0Stack[$__custosHistogram45_0Top - 1] + 1;
$__custosHistogram45_0Width = $__custosHistogram45_0Count - $__custosHistogram45_0Left;$__custosHistogram45_0Area = $heights[$__custosHistogram45_0At] * $__custosHistogram45_0Width;if ($__custosHistogram45_0Area > $best) {$best = $__custosHistogram45_0Area;}unset($__custosHistogram45_0Stack[$__custosHistogram45_0Top]);
}
unset($__custosHistogram45_0Count, $__custosHistogram45_0Bound, $__custosHistogram45_0Ordinal, $__custosHistogram45_0Key, $__custosHistogram45_0Value, $__custosHistogram45_0Ok, $__custosHistogram45_0Stack, $__custosHistogram45_0Top, $__custosHistogram45_0Position, $__custosHistogram45_0At, $__custosHistogram45_0Left, $__custosHistogram45_0Width, $__custosHistogram45_0Area);
return $best;
}
unset($__custosHistogram45_0Count, $__custosHistogram45_0Bound, $__custosHistogram45_0Ordinal, $__custosHistogram45_0Key, $__custosHistogram45_0Value, $__custosHistogram45_0Ok, $__custosHistogram45_0Stack, $__custosHistogram45_0Top, $__custosHistogram45_0Position, $__custosHistogram45_0At, $__custosHistogram45_0Left, $__custosHistogram45_0Width, $__custosHistogram45_0Area);

    $size = count($heights);
    $best = 0;
    for ($i = 0; $i < $size; $i++) {
        $minimum = PHP_INT_MAX;
        for ($j = $i; $j < $size; $j++) {
            if ($heights[$j] < $minimum) {
                $minimum = $heights[$j];
            }
            $area = $minimum * ($j - $i + 1);
            if ($area > $best) {
                $best = $area;
            }
        }
    }
    return $best;

}
