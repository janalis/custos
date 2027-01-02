<?php
curl_setopt_array($h, [CURLOPT_TIMEOUT => 5, CURLOPT_WRITEFUNCTION => <warning descr="Return the number of bytes handled by the write callback.">function ($h, $data) {
    echo $data;
}</warning>]);
curl_setopt_array($h, [CURLOPT_WRITEFUNCTION => function ($h, $data) {
    echo $data;

    return strlen($data);
}]);
