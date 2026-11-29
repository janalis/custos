<?php
function keyMembership(array $needles, array $map) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = (\is_int($needle) ? \array_key_exists($needle, $map) : (\is_string($needle) ? ((\array_key_first(array($needle => true)) === $needle) ? \array_key_exists($needle, $map) : in_array($needle, array_keys($map), true)) : false));
    }
    return $result;
}
