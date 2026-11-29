<?php
function rotateList(array $values, int $steps) {
$__custosRotation53_0Count = \count($values);$__custosRotation53_0Ok = $__custosRotation53_0Count >= 2 && $steps >= 2;$__custosRotation53_0Ordinal = 0;
if ($__custosRotation53_0Ok) {
foreach ($values as $__custosRotation53_0Key => $__custosRotation53_0Value) {
if ($__custosRotation53_0Key !== $__custosRotation53_0Ordinal || (!\is_scalar($__custosRotation53_0Value) && $__custosRotation53_0Value !== null) || \ReflectionReference::fromArrayElement($values, $__custosRotation53_0Key) !== null) {$__custosRotation53_0Ok = false;break;}$__custosRotation53_0Ordinal++;
}
unset($__custosRotation53_0Key,$__custosRotation53_0Value);
}
if ($__custosRotation53_0Ok) {
$__custosRotation53_0Offset = $steps % $__custosRotation53_0Count;
$values = \array_merge(\array_slice($values, $__custosRotation53_0Offset), \array_slice($values, 0, $__custosRotation53_0Offset));
\reset($values);
unset($__custosRotation53_0Count, $__custosRotation53_0Ordinal, $__custosRotation53_0Key, $__custosRotation53_0Value, $__custosRotation53_0Ok, $__custosRotation53_0Offset);
return $values;
}
unset($__custosRotation53_0Count, $__custosRotation53_0Ordinal, $__custosRotation53_0Key, $__custosRotation53_0Value, $__custosRotation53_0Ok, $__custosRotation53_0Offset);

    for ($i = 0; $i < $steps; $i++) {
        $first = array_shift($values);
        $values[] = $first;
    }
    return $values;

}
