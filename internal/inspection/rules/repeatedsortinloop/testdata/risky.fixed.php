<?php function ordered(array $xs, array $ys) { $__custosCache = null;
foreach($xs as $x) { $__custosCache ?? (($__custosResult = sort($ys)) && !\array_filter(
    \array_keys($ys),
    static fn ($k) => !\is_int($ys[$k]) || \ReflectionReference::fromArrayElement($ys, $k)
) ? $__custosCache = $__custosResult : $__custosResult); } return $ys; }
