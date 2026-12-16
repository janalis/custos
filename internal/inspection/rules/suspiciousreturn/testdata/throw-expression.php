<?php
function d($x) {
    try {
        $y = $x ?? throw new LogicException();
    } finally {
        <error descr="Do not return from 'finally': it discards the try block's return value or exception.">return $y ?? null;</error>
    }
}
