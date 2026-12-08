<?php
function bytes(string $remaining) {
return $remaining === '' ? array() : \str_split($remaining);
}
