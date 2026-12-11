<?php
function joined(array $fragments) {
    foreach ($fragments as $__custosKey => $__custosValue) {
        if (!\is_string($__custosValue) || \ReflectionReference::fromArrayElement($fragments, $__custosKey) !== null) {
            unset($__custosKey, $__custosValue);
            $result = '';
            foreach ($fragments as $fragment) {
                $result = $fragment . $result;
            }
            return $result;
        }
    }

    return \implode('', \array_reverse($fragments));
}
