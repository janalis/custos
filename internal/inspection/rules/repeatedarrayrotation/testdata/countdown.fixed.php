<?php
function rotate_list(array $values,int $steps){
$__custosRotation52_0Count = \count($values);$__custosRotation52_0Ok = $__custosRotation52_0Count >= 2 && $steps >= 2;$__custosRotation52_0Ordinal = 0;
if ($__custosRotation52_0Ok) {
foreach ($values as $__custosRotation52_0Key => $__custosRotation52_0Value) {
if ($__custosRotation52_0Key !== $__custosRotation52_0Ordinal || (!\is_scalar($__custosRotation52_0Value) && $__custosRotation52_0Value !== null) || \ReflectionReference::fromArrayElement($values, $__custosRotation52_0Key) !== null) {$__custosRotation52_0Ok = false;break;}$__custosRotation52_0Ordinal++;
}
unset($__custosRotation52_0Key,$__custosRotation52_0Value);
}
if ($__custosRotation52_0Ok) {
$__custosRotation52_0Offset = $steps % $__custosRotation52_0Count;
$values = \array_merge(\array_slice($values, $__custosRotation52_0Offset), \array_slice($values, 0, $__custosRotation52_0Offset));
\reset($values);
unset($__custosRotation52_0Count, $__custosRotation52_0Ordinal, $__custosRotation52_0Key, $__custosRotation52_0Value, $__custosRotation52_0Ok, $__custosRotation52_0Offset);
return $values;
}
unset($__custosRotation52_0Count, $__custosRotation52_0Ordinal, $__custosRotation52_0Key, $__custosRotation52_0Value, $__custosRotation52_0Ok, $__custosRotation52_0Offset);
for($i=$steps;$i>0;$i--){$first=array_shift($values);$values[]=$first;}return $values;
}
