<?php
function encrypt(string $data)
{
    $iv = random_bytes(12);

    return openssl_encrypt($data, 'aes-256-cbc', <warning descr="Derive an encryption key from the password.">$_POST['password']</warning>, OPENSSL_RAW_DATA, $iv);
}
