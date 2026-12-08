<?php

// The false constant may be written first.
function yoda($url)
{
    $ch = curl_init('https://example.invalid/api');
    if (false !== <warning descr="Check the HTTP response status before reporting success.">curl_exec($ch)</warning>) {
        return true;
    }
    return false;
}

function yodaParenthesized($url)
{
    $ch = curl_init('https://example.invalid/api');
    if (false !== (<warning descr="Check the HTTP response status before reporting success.">curl_exec($ch)</warning>)) {
        return true;
    }
    return false;
}

// Mirrored, but the transfer fails on HTTP errors.
function yodaFailOnError($url)
{
    $ch = curl_init('https://example.invalid/api');
    curl_setopt($ch, CURLOPT_FAILONERROR, true);
    if (false !== curl_exec($ch)) {
        return true;
    }
    return false;
}

// Mirrored against true, which is not the failure value.
function yodaTrue($url)
{
    $ch = curl_init('https://example.invalid/api');
    if (true !== curl_exec($ch)) {
        return true;
    }
    return false;
}
