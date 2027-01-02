<?php
function delivered()
{
    $h = curl_init('https://example.test');
    curl_setopt_array($h, [CURLOPT_RETURNTRANSFER => true]);
    if (<warning descr="Check the HTTP response status before reporting success.">curl_exec($h)</warning> !== false) {
        return true;
    }
}

function checked()
{
    $h = curl_init('https://example.test');
    curl_setopt_array($h, [CURLOPT_RETURNTRANSFER => true, CURLOPT_FAILONERROR => true]);
    if (curl_exec($h) !== false) {
        return true;
    }
}
