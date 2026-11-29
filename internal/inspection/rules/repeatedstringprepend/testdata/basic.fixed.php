<?php
function joined(array $fragments) {
foreach ($fragments as $__custosStringPrependKey => $__custosStringPrependValue) {
if (!\is_string($__custosStringPrependValue) || \ReflectionReference::fromArrayElement($fragments, $__custosStringPrependKey) !== null) {unset($__custosStringPrependKey,$__custosStringPrependValue);
    $result = '';
    foreach ($fragments as $fragment) {
        $result = $fragment . $result;
    }
    return $result;
}
}
unset($__custosStringPrependKey, $__custosStringPrependValue);
return \implode('', \array_reverse($fragments));
}
