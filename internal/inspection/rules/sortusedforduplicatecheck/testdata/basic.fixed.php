<?php
function duplicates(array $items) {
    foreach ($items as $__custosKey => $__custosValue) {
        if (!\is_int($__custosValue) || \ReflectionReference::fromArrayElement($items, $__custosKey) !== null) {
            unset($__custosKey, $__custosValue);
            sort($items);
            for ($i = 1; $i < count($items); $i++) {
                if ($items[$i] === $items[$i - 1]) {
                    return true;
                }
            }
            return false;
        }
    }

    return \count(\array_flip($items)) !== \count($items);
}
