<?php
// presets: per; set: line_length=60

$m = match ($a) {
    1,
    2 => 'x',
    default => 'y',
};
$n = match ($a) {
    1,
    2 => 'x',
    default => 'y',
};
$o = match ($a) {
    1, 2 => 'xxxxxxxxxxxxxxxxxxxx',
    3 => 'yyyyyyyyyyyyyyyyyyyy',
};
