<?php
$h = curl_init();
curl_setopt_array($h, [
    CURLOPT_POSTFIELDS => ['name' => 'x'],
    CURLOPT_HTTPHEADER => <warning descr="Encode the request body as JSON before declaring JSON content.">['Content-Type: application/json']</warning>,
]);
curl_exec($h);

$encoded = curl_init();
curl_setopt_array($encoded, [
    CURLOPT_POSTFIELDS => '{"name":"x"}',
    CURLOPT_HTTPHEADER => ['Content-Type: application/json'],
]);
curl_exec($encoded);
