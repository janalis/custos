<?php
$h = curl_init();
curl_setopt_array($h, [CURLOPT_HTTPHEADER => ['Authorization: Bearer x']]);
curl_setopt($h, CURLOPT_HTTPHEADER, <warning descr="Combine HTTP headers before setting the final list.">['Accept: application/json']</warning>);
curl_exec($h);

$options = [CURLOPT_HTTPHEADER => <warning descr="Combine HTTP headers before setting the final list.">['Accept: application/json']</warning>];
$late = curl_init();
curl_setopt($late, CURLOPT_HTTPHEADER, ['Authorization: Bearer x']);
curl_setopt_array($late, $options);
curl_exec($late);

$kept = curl_init();
curl_setopt_array($kept, [CURLOPT_HTTPHEADER => ['Accept: application/json']]);
curl_setopt_array($kept, [CURLOPT_HTTPHEADER => ['Accept: application/json', 'Authorization: Bearer x']]);
curl_exec($kept);

$unknown = curl_init();
curl_setopt($unknown, CURLOPT_HTTPHEADER, ['Authorization: Bearer x']);
curl_setopt($unknown, CURLOPT_HTTPHEADER, ['Accept: application/json']);
curl_setopt_array($unknown, $more);
curl_exec($unknown);
