<?php
function viaGlobal(&$config)
{
    global $config;
    unset($config);
}

function viaStatic($cache, $other)
{
    static $cache;
    unset($cache);
    <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">unset($other);</weak_warning>
}

function beforeRebinding($state)
{
    <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">unset($state);</weak_warning>
    global $state;
    unset($state);
}

function nestedRebinding($p)
{
    $f = function () { global $p; };
    <weak_warning descr="Remove this unset(): unsetting a parameter only drops the local variable.">unset($p);</weak_warning>
}
