<?php
$h = curl_init();
curl_setopt_array($h, [CURLOPT_HEADER => true, CURLOPT_RETURNTRANSFER => true]);
$body = curl_exec($h);
$data = <warning descr="Keep HTTP headers separate from the decoded JSON body.">json_decode($body)</warning>;

$plain = curl_init();
curl_setopt_array($plain, [CURLOPT_HEADER => false, CURLOPT_RETURNTRANSFER => true]);
$text = curl_exec($plain);
$decoded = json_decode($text);
