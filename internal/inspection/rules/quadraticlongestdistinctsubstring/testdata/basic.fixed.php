<?php
function distinctLength(string $text) {
$__custosDistinct44_0Count = \strlen($text);
$__custosDistinct44_0Last = \array_fill(0, 256, -1);
$__custosDistinct44_0Left = 0;$best = 0;
for ($__custosDistinct44_0Position = 0; $__custosDistinct44_0Position < $__custosDistinct44_0Count; $__custosDistinct44_0Position++) {
$__custosDistinct44_0Byte = \ord($text[$__custosDistinct44_0Position]);
if ($__custosDistinct44_0Last[$__custosDistinct44_0Byte] >= $__custosDistinct44_0Left) {$__custosDistinct44_0Left = $__custosDistinct44_0Last[$__custosDistinct44_0Byte] + 1;}
$__custosDistinct44_0Last[$__custosDistinct44_0Byte] = $__custosDistinct44_0Position;
$__custosDistinct44_0Length = $__custosDistinct44_0Position - $__custosDistinct44_0Left + 1;
if ($__custosDistinct44_0Length > $best) {$best = $__custosDistinct44_0Length;}
}
unset($__custosDistinct44_0Count, $__custosDistinct44_0Last, $__custosDistinct44_0Left, $__custosDistinct44_0Position, $__custosDistinct44_0Byte, $__custosDistinct44_0Length);
return $best;
}
