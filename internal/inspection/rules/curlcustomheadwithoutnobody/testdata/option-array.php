<?php
$h = curl_init();
curl_setopt_array($h, [CURLOPT_CUSTOMREQUEST => 'HEAD', CURLOPT_TIMEOUT => 5]);
<warning descr="Use CURLOPT_NOBODY for a HEAD transfer.">curl_exec($h)</warning>;

$get = curl_init();
curl_setopt_array($get, [CURLOPT_NOBODY => true, CURLOPT_HTTPGET => true, CURLOPT_CUSTOMREQUEST => 'HEAD']);
<warning descr="Use CURLOPT_NOBODY for a HEAD transfer.">curl_exec($get)</warning>;

$options = [CURLOPT_NOBODY => true];
$quiet = curl_init();
curl_setopt_array($quiet, [CURLOPT_CUSTOMREQUEST => 'HEAD', CURLOPT_HTTPGET => true]);
curl_setopt_array($quiet, $options);
curl_exec($quiet);

$unknown = curl_init();
curl_setopt_array($unknown, [CURLOPT_CUSTOMREQUEST => 'HEAD', $name => true]);
curl_exec($unknown);
