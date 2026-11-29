<?php
function selected(array $items,array $hay){return array_filter($items,(function ($hay) {
$__custosMembership56_0Build = static function ($__custosMembership56_0Values) {
if (!\is_array($__custosMembership56_0Values)) {return array(false, array());}
$__custosMembership56_0Index = array();
foreach ($__custosMembership56_0Values as $__custosMembership56_0Key => $__custosMembership56_0Value) {
if ((!\is_int($__custosMembership56_0Value) && !\is_string($__custosMembership56_0Value)) || \ReflectionReference::fromArrayElement($__custosMembership56_0Values, $__custosMembership56_0Key) !== null) {return array(false, array());}
$__custosMembership56_0Index[(\is_int($__custosMembership56_0Value) ? 'i:' : 's:') . $__custosMembership56_0Value] = true;
}
return array(true, $__custosMembership56_0Index);
};
$__custosMembership56_0Match = static function ($__custosMembership56_0Needle, $__custosMembership56_0Values, $__custosMembership56_0State) {
if (!$__custosMembership56_0State[0] || (!\is_int($__custosMembership56_0Needle) && !\is_string($__custosMembership56_0Needle))) {return \in_array($__custosMembership56_0Needle, $__custosMembership56_0Values, true);}
return isset($__custosMembership56_0State[1][(\is_int($__custosMembership56_0Needle) ? 'i:' : 's:') . $__custosMembership56_0Needle]);
};
$__custosMembership56_0State = $__custosMembership56_0Build($hay);
return static fn($item): bool => $__custosMembership56_0Match($item, $hay, $__custosMembership56_0State);
})($hay));}
