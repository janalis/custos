<?php
function requirements(array $packages, array $devNames) {
    $out = [];
    $__custosMembership129_0State = null;
$__custosMembership129_0Build = static function ($__custosMembership129_0Values) {
if (!\is_array($__custosMembership129_0Values)) {return array(false, array());}
$__custosMembership129_0Index = array();
foreach ($__custosMembership129_0Values as $__custosMembership129_0Key => $__custosMembership129_0Value) {
if ((!\is_int($__custosMembership129_0Value) && !\is_string($__custosMembership129_0Value)) || \ReflectionReference::fromArrayElement($__custosMembership129_0Values, $__custosMembership129_0Key) !== null) {return array(false, array());}
$__custosMembership129_0Index[(\is_int($__custosMembership129_0Value) ? 'i:' : 's:') . $__custosMembership129_0Value] = true;
}
return array(true, $__custosMembership129_0Index);
};
$__custosMembership129_0Match = static function ($__custosMembership129_0Needle, $__custosMembership129_0Values, $__custosMembership129_0State) {
if (!$__custosMembership129_0State[0] || (!\is_int($__custosMembership129_0Needle) && !\is_string($__custosMembership129_0Needle))) {return \in_array($__custosMembership129_0Needle, $__custosMembership129_0Values, true);}
return isset($__custosMembership129_0State[1][(\is_int($__custosMembership129_0Needle) ? 'i:' : 's:') . $__custosMembership129_0Needle]);
};
foreach ($packages as $package) {
        if ($__custosMembership129_0Match($package['name'], $devNames, ($__custosMembership129_0State ??= $__custosMembership129_0Build($devNames)))) {
            continue;
        }
        foreach ($package['requires'] as $link) {
            $out[] = $link;
        }
    }
unset($__custosMembership129_0State, $__custosMembership129_0Build, $__custosMembership129_0Match);
    return $out;
}
