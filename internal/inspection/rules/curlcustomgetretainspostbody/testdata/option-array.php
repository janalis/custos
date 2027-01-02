<?php
$h = curl_init();
curl_setopt_array($h, [CURLOPT_POSTFIELDS => 'a=1', CURLOPT_CUSTOMREQUEST => 'GET']);
<warning descr="Clear the request body before switching to GET.">curl_exec($h)</warning>;

$reset = [CURLOPT_HTTPGET => true];
$cleared = curl_init();
curl_setopt_array($cleared, [CURLOPT_POSTFIELDS => 'a=1', CURLOPT_CUSTOMREQUEST => 'GET']);
curl_setopt_array($cleared, $reset);
curl_exec($cleared);

$first = curl_init();
curl_setopt_array($first, [CURLOPT_CUSTOMREQUEST => 'GET', CURLOPT_POSTFIELDS => 'a=1']);
curl_exec($first);
