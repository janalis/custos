<?php
/** @param int[][] $groups */
function boundHaystack(array $groups, array $items) {
    foreach ($groups as $hay) {
        $__custosMembership171_0State = null;
$__custosMembership171_0Build = static function ($__custosMembership171_0Values) {
if (!\is_array($__custosMembership171_0Values)) {return array(false, array());}
$__custosMembership171_0Index = array();
foreach ($__custosMembership171_0Values as $__custosMembership171_0Key => $__custosMembership171_0Value) {
if ((!\is_int($__custosMembership171_0Value) && !\is_string($__custosMembership171_0Value)) || \ReflectionReference::fromArrayElement($__custosMembership171_0Values, $__custosMembership171_0Key) !== null) {return array(false, array());}
$__custosMembership171_0Index[(\is_int($__custosMembership171_0Value) ? 'i:' : 's:') . $__custosMembership171_0Value] = true;
}
return array(true, $__custosMembership171_0Index);
};
$__custosMembership171_0Match = static function ($__custosMembership171_0Needle, $__custosMembership171_0Values, $__custosMembership171_0State) {
if (!$__custosMembership171_0State[0] || (!\is_int($__custosMembership171_0Needle) && !\is_string($__custosMembership171_0Needle))) {return \in_array($__custosMembership171_0Needle, $__custosMembership171_0Values, true);}
return isset($__custosMembership171_0State[1][(\is_int($__custosMembership171_0Needle) ? 'i:' : 's:') . $__custosMembership171_0Needle]);
};
foreach ($items as $v) {
            if ($__custosMembership171_0Match($v, $hay, ($__custosMembership171_0State ??= $__custosMembership171_0Build($hay)))) {
                echo $v;
            }
        }
unset($__custosMembership171_0State, $__custosMembership171_0Build, $__custosMembership171_0Match);
    }
}
