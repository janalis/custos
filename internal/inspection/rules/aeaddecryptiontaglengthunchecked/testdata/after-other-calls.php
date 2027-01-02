<?php
function decrypt(string $data, string $key)
{
    $iv = substr($data, 0, 12);

    return openssl_decrypt(substr($data, 12), 'aes-256-gcm', $key, OPENSSL_RAW_DATA, $iv, <warning descr="Validate the authentication tag length before decrypting.">$_POST['tag']</warning>);
}
