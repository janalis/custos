<?php class Worker {public function ordered(array $xs,array $ys){$trace=[];$__custosCache = null;
foreach($xs as $x){if($x<0){continue;}$ok=($__custosCache ?? (($__custosResult = sort($ys)) && !\array_filter(
    \array_keys($ys),
    static fn ($k) => !\is_int($ys[$k]) || \ReflectionReference::fromArrayElement($ys, $k)
) ? $__custosCache = $__custosResult : $__custosResult));$trace[]=$x;}return [$ys,$trace,$ok??null];}}
