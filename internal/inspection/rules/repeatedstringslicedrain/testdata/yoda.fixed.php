<?php
function bytes(string $remaining) {
    return $remaining === '' ? [] : \str_split($remaining);
}
