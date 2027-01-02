<?php
$h = curl_init();
<warning descr="Protect basic authentication with HTTPS.">curl_setopt_array($h, [CURLOPT_URL => 'http://example.test', CURLOPT_USERPWD => 'user:secret'])</warning>;
curl_exec($h);

$secure = curl_init('http://example.test');
curl_setopt_array($secure, [CURLOPT_USERPWD => 'user:secret', CURLOPT_URL => 'https://example.test']);
curl_exec($secure);

$digest = curl_init('http://example.test');
curl_setopt_array($digest, [CURLOPT_USERPWD => 'user:secret', CURLOPT_HTTPAUTH => CURLAUTH_DIGEST]);
curl_exec($digest);
