<?php
function sameArgs($a) {
    <error descr="Fix one of the compared strings: both are the same expression.">strcmp($a->Name(), $a->name())</error>;
    <error descr="Fix one of the compared strings: both are the same expression.">strcmp(Util::Pick($a), util::pick($a))</error>;
    strcmp($a->name, $a->Name);
}
