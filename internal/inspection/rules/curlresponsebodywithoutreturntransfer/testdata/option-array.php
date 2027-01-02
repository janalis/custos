<?php
$h = curl_init();
curl_setopt_array($h, [CURLOPT_TIMEOUT => 5]);
$body = curl_exec($h);
$data = <warning descr="Enable response-body return before decoding curl output.">json_decode($body)</warning>;

$returned = curl_init();
curl_setopt_array($returned, [CURLOPT_TIMEOUT => 5, CURLOPT_RETURNTRANSFER => true]);
$text = curl_exec($returned);
$decoded = json_decode($text);

$unknown = curl_init();
curl_setopt_array($unknown, $options);
$maybe = curl_exec($unknown);
$value = json_decode($maybe);
