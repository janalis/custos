<?php
function ordered(array $items) {
    $__custosBubbleExpected = 0;
    foreach ($items as $__custosBubbleKey => $__custosBubbleValue) {
        if (
            $__custosBubbleKey !== $__custosBubbleExpected
            || !\is_int($__custosBubbleValue)
            || \ReflectionReference::fromArrayElement($items, $__custosBubbleKey) !== null
        ) {
            unset($__custosBubbleExpected, $__custosBubbleKey, $__custosBubbleValue);
            $n = count($items);
            for ($i = 0; $i < $n; $i++) {
                for ($j = 0; $j < $n - $i - 1; $j++) {
                    if ($items[$j] > $items[$j + 1]) {
                        $saved = $items[$j];
                        $items[$j] = $items[$j + 1];
                        $items[$j + 1] = $saved;
                    }
                }
            }
            return $items;
        }
        ++$__custosBubbleExpected;
    }
    \sort($items, \SORT_REGULAR);

    return $items;
}
