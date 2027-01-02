<?php
$h = curl_init();
curl_setopt_array($h, [CURLOPT_POST => true, <warning descr="Configure a consistent final HTTP request method.">CURLOPT_HTTPGET</warning> => true]);
curl_exec($h);

$options = [<warning descr="Configure a consistent final HTTP request method.">CURLOPT_HTTPGET</warning> => true];
$late = curl_init();
curl_setopt($late, CURLOPT_POST, true);
curl_setopt_array($late, $options);
curl_exec($late);

$consistent = curl_init();
curl_setopt_array($consistent, [CURLOPT_POST => true, CURLOPT_HTTPGET => false]);
curl_exec($consistent);
