<?php
function drain(array $items) {
    foreach ($items as $__custosKey => $__custosValue) {
        if (!\is_scalar($__custosValue ?? 0) || \ReflectionReference::fromArrayElement($items, $__custosKey) !== null) {
            unset($__custosKey, $__custosValue);
            $result = [];
            while (!empty($items)) {
                $result[] = array_shift($items);
            }
            return $result;
        }
    }
    \reset($items);

    return \array_values($items);
}
