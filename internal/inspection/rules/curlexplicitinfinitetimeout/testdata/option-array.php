<?php
$h = curl_init();
curl_setopt_array($h, [CURLOPT_URL => 'https://example.test', CURLOPT_TIMEOUT => 0]);
<warning descr="Set a finite transfer timeout.">curl_exec($h)</warning>;

$bounded = curl_init();
curl_setopt_array($bounded, [CURLOPT_TIMEOUT => 0, CURLOPT_TIMEOUT_MS => 500]);
curl_exec($bounded);

$twice = curl_init();
curl_setopt_array($twice, [CURLOPT_TIMEOUT => 0, CURLOPT_TIMEOUT => 30]);
curl_exec($twice);
