<?php class Worker {public function ordered(array $xs,array $ys){$trace=[];$__custosSortCache = null;
foreach($xs as $x){if($x<0){continue;}$ok=($__custosSortCache ?? (static function () use (&$ys, &$__custosSortCache) {
 if (!\is_array($ys)) {return sort($ys);}
 foreach ($ys as $__custosSortKey => $__custosSortValue) {
 if (!\is_int($__custosSortValue) || \ReflectionReference::fromArrayElement($ys, $__custosSortKey) !== null) {return sort($ys);}
 }
 return $__custosSortCache = sort($ys);
 })());$trace[]=$x;}return [$ys,$trace,$ok??null];}}
