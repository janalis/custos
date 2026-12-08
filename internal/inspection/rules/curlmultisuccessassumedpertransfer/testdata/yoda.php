<?php

// The success constant may be written first.
function yodaIdentical()
{
    $h = curl_multi_init();
    curl_multi_add_handle($h, curl_init());
    if (CURLM_OK === <warning descr="Inspect each completed transfer result.">curl_multi_exec($h, $running)</warning> && !$running) {
        return true;
    }
}

function yodaEqual()
{
    $h = curl_multi_init();
    curl_multi_add_handle($h, curl_init());
    if (CURLM_OK == <warning descr="Inspect each completed transfer result.">curl_multi_exec($h, $running)</warning> && !$running) {
        return true;
    }
}

// Mirrored, but the per-transfer results are read by a helper first.
function yodaInspected()
{
    $h = curl_multi_init();
    curl_multi_add_handle($h, curl_init());
    inspect($h);
    if (CURLM_OK === curl_multi_exec($h, $running) && !$running) {
        return true;
    }
}

// Mirrored against another constant.
function yodaOtherConstant()
{
    $h = curl_multi_init();
    curl_multi_add_handle($h, curl_init());
    if (CURLM_CALL_MULTI_PERFORM === curl_multi_exec($h, $running) && !$running) {
        return true;
    }
}
