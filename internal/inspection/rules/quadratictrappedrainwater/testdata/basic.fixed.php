<?php
function trappedWater(array $heights) {
$__custosRainWater44_0Count = \count($heights);$__custosRainWater44_0Bound = $__custosRainWater44_0Count === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, $__custosRainWater44_0Count);$__custosRainWater44_0Ordinal = 0;$__custosRainWater44_0Ok = true;
foreach ($heights as $__custosRainWater44_0Key => $__custosRainWater44_0Value) {
if ($__custosRainWater44_0Key !== $__custosRainWater44_0Ordinal || !\is_int($__custosRainWater44_0Value) || $__custosRainWater44_0Value < 0 || $__custosRainWater44_0Value > $__custosRainWater44_0Bound || \ReflectionReference::fromArrayElement($heights, $__custosRainWater44_0Key) !== null) {$__custosRainWater44_0Ok = false;break;}$__custosRainWater44_0Ordinal++;
}
unset($__custosRainWater44_0Key,$__custosRainWater44_0Value);
if ($__custosRainWater44_0Ok) {
$__custosRainWater44_0Left = 0;$__custosRainWater44_0Right = $__custosRainWater44_0Count - 1;$__custosRainWater44_0LeftMax = 0;$__custosRainWater44_0RightMax = 0;$water = 0;
while ($__custosRainWater44_0Left <= $__custosRainWater44_0Right) {
if ($heights[$__custosRainWater44_0Left] <= $heights[$__custosRainWater44_0Right]) {
if ($heights[$__custosRainWater44_0Left] > $__custosRainWater44_0LeftMax) {$__custosRainWater44_0LeftMax = $heights[$__custosRainWater44_0Left];}
$water += $__custosRainWater44_0LeftMax - $heights[$__custosRainWater44_0Left];$__custosRainWater44_0Left++;
} else {
if ($heights[$__custosRainWater44_0Right] > $__custosRainWater44_0RightMax) {$__custosRainWater44_0RightMax = $heights[$__custosRainWater44_0Right];}
$water += $__custosRainWater44_0RightMax - $heights[$__custosRainWater44_0Right];$__custosRainWater44_0Right--;
}
}
unset($__custosRainWater44_0Count, $__custosRainWater44_0Bound, $__custosRainWater44_0Ordinal, $__custosRainWater44_0Key, $__custosRainWater44_0Value, $__custosRainWater44_0Ok, $__custosRainWater44_0Left, $__custosRainWater44_0Right, $__custosRainWater44_0LeftMax, $__custosRainWater44_0RightMax);
return $water;
}
unset($__custosRainWater44_0Count, $__custosRainWater44_0Bound, $__custosRainWater44_0Ordinal, $__custosRainWater44_0Key, $__custosRainWater44_0Value, $__custosRainWater44_0Ok, $__custosRainWater44_0Left, $__custosRainWater44_0Right, $__custosRainWater44_0LeftMax, $__custosRainWater44_0RightMax);

    $size = count($heights);
    $water = 0;
    for ($i = 0; $i < $size; $i++) {
        $left = 0;
        for ($j = 0; $j <= $i; $j++) {
            if ($heights[$j] > $left) {
                $left = $heights[$j];
            }
        }
        $right = 0;
        for ($j = $i; $j < $size; $j++) {
            if ($heights[$j] > $right) {
                $right = $heights[$j];
            }
        }
        $water += min($left, $right) - $heights[$i];
    }
    return $water;

}
