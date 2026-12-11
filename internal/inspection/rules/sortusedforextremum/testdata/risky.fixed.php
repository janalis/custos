<?php
function smallest(array $values) {
    if ($values === [] || \array_filter($values, static fn ($v) => !\is_int($v))) {
        sort($values);
        return $values[0];
    }

    return \min($values);
}
