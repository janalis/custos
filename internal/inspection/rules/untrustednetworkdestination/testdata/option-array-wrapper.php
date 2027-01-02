<?php
function request(string $url, int $timeout)
{
    $h = curl_init();
    curl_setopt_array($h, [CURLOPT_TIMEOUT => $timeout, CURLOPT_URL => $url, CURLOPT_RETURNTRANSFER => true]);

    return curl_exec($h);
}

function requestLater(string $url)
{
    $options = [CURLOPT_URL => $url];
    $h = curl_init();
    curl_setopt_array($h, $options);

    return curl_exec($h);
}

<error descr="Validate the outbound network destination and redirects.">request($_GET['url'], 5)</error>;
<error descr="Validate the outbound network destination and redirects.">requestLater($_GET['url'])</error>;
request('https://example.test/', (int) $_GET['timeout']);
