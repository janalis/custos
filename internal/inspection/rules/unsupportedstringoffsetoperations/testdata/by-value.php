<?php
function describe(string $title, string $suffix) {
    $length = strlen($title);
    $copy = $title;
    $parts = [$title, &$suffix];
    announce(text: $title, level: $length);
    announce($title, $length, $copy);
    shout(loud: $title);
    mystery(label: $title);
    <error descr="Do not append with [] to a string: it is a fatal error.">$title[]</error> = 'x';
}

function announce(string $text, int $level) {
}

function shout(string &$other, string $loud = '') {
}
