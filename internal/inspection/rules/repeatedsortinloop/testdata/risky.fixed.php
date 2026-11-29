<?php function ordered(array $xs, array $ys) { $__custosSortCache = null;
foreach($xs as $x) { ($__custosSortCache ?? (static function () use (&$ys, &$__custosSortCache) {
 if (!\is_array($ys)) {return sort($ys);}
 foreach ($ys as $__custosSortKey => $__custosSortValue) {
 if (!\is_int($__custosSortValue) || \ReflectionReference::fromArrayElement($ys, $__custosSortKey) !== null) {return sort($ys);}
 }
 return $__custosSortCache = sort($ys);
 })()); } return $ys; }
