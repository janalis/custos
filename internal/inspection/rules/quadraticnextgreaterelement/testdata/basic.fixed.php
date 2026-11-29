<?php
function nextGreater(array $values) {
$__custosNextGreater42_0Count = \count($values);
$__custosNextGreater42_0Ok = true;$__custosNextGreater42_0Ordinal = 0;
foreach ($values as $__custosNextGreater42_0Key => $__custosNextGreater42_0Value) {
if ($__custosNextGreater42_0Key !== $__custosNextGreater42_0Ordinal || !\is_int($__custosNextGreater42_0Value) || \ReflectionReference::fromArrayElement($values, $__custosNextGreater42_0Key) !== null) {$__custosNextGreater42_0Ok = false; break;}
$__custosNextGreater42_0Ordinal++;
}
unset($__custosNextGreater42_0Key, $__custosNextGreater42_0Value);
if ($__custosNextGreater42_0Ok) {
$out = \array_fill(0, $__custosNextGreater42_0Count, null);
$__custosNextGreater42_0Stack = array();$__custosNextGreater42_0Top = 0;
foreach ($values as $__custosNextGreater42_0Key => $__custosNextGreater42_0Value) {
while ($__custosNextGreater42_0Top > 0 && $values[$__custosNextGreater42_0Stack[$__custosNextGreater42_0Top - 1]] < $__custosNextGreater42_0Value) {
$__custosNextGreater42_0Top--;$__custosNextGreater42_0Position = $__custosNextGreater42_0Stack[$__custosNextGreater42_0Top];$out[$__custosNextGreater42_0Position] = $__custosNextGreater42_0Value;unset($__custosNextGreater42_0Stack[$__custosNextGreater42_0Top]);
}
$__custosNextGreater42_0Stack[$__custosNextGreater42_0Top] = $__custosNextGreater42_0Key;$__custosNextGreater42_0Top++;
}
unset($__custosNextGreater42_0Count, $__custosNextGreater42_0Ordinal, $__custosNextGreater42_0Key, $__custosNextGreater42_0Value, $__custosNextGreater42_0Ok, $__custosNextGreater42_0Stack, $__custosNextGreater42_0Top, $__custosNextGreater42_0Position);
return $out;
}
unset($__custosNextGreater42_0Count, $__custosNextGreater42_0Ordinal, $__custosNextGreater42_0Key, $__custosNextGreater42_0Value, $__custosNextGreater42_0Ok, $__custosNextGreater42_0Stack, $__custosNextGreater42_0Top, $__custosNextGreater42_0Position);

    $size = count($values);
    $out = [];
    for ($i = 0; $i < $size; $i++) {
        $next = null;
        for ($j = $i + 1; $j < $size; $j++) {
            if ($values[$j] > $values[$i]) {
                $next = $values[$j];
                break;
            }
        }
        $out[] = $next;
    }
    return $out;

}
