<?php
foreach ($queue as <error descr="Add a target to this destructuring pattern: PHP 7+ rejects an empty one with a fatal error.">list</error>(, , )) {
    tick();
}
foreach ($queue as <error descr="Add a target to this destructuring pattern: PHP 7+ rejects an empty one with a fatal error.">[</error>]) {
    tick();
}
foreach ($queue as <error descr="Add a target to this destructuring pattern: PHP 7+ rejects an empty one with a fatal error.">[</error>[], list()]) {
    tick();
}
