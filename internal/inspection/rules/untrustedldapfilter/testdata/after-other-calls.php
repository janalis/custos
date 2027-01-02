<?php
function find(string $host, string $base)
{
    $ldap = ldap_connect($host);
    ldap_set_option($ldap, LDAP_OPT_PROTOCOL_VERSION, 3);

    return ldap_search($ldap, $base, <warning descr="Escape request data for LDAP filter syntax.">'(uid=' . $_GET['user'] . ')'</warning>);
}

function checked($ldap, string $base)
{
    if (!preg_match('/^\w+$/', $_GET['user'])) {
        return null;
    }

    return ldap_search($ldap, $base, '(uid=' . $_GET['user'] . ')');
}

function cleaned($ldap, string $base)
{
    cleanRequest();

    return ldap_search($ldap, $base, '(uid=' . $_GET['user'] . ')');
}

function byAddress($ldap, string $base)
{
    return ldap_search($ldap, $base, '(ipHostNumber=' . $_SERVER['REMOTE_ADDR'] . ')');
}
