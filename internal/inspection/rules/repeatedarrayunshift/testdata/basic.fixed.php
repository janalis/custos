<?php
function reversed(array $items) {
    foreach ($items as $__custosKey => $__custosValue) {
        if (!\is_scalar($__custosValue ?? 0) || \ReflectionReference::fromArrayElement($items, $__custosKey) !== null) {
            unset($__custosKey, $__custosValue);
            $result = [];
            foreach ($items as $value) {
                array_unshift($result, $value);
            }
            return $result;
        }
    }

    return \array_reverse(\array_values($items));
}
