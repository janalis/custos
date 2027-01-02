<?php
$h = curl_init();
curl_setopt_array($h, [
    CURLOPT_FOLLOWLOCATION => true,
    <warning descr="Restrict credential forwarding across redirects.">CURLOPT_UNRESTRICTED_AUTH</warning> => true,
    CURLOPT_USERPWD => 'user:secret',
]);
curl_exec($h);

$restricted = curl_init();
curl_setopt_array($restricted, [
    CURLOPT_FOLLOWLOCATION => true,
    CURLOPT_UNRESTRICTED_AUTH => false,
    CURLOPT_USERPWD => 'user:secret',
]);
curl_exec($restricted);
