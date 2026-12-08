<?php
// The false constant may be written first.
function yoda($s, string $secret): void
{
    if (!stream_set_blocking($s, false)) { return; }
    if (false !== <warning descr="Require a completed TLS handshake before writing.">stream_socket_enable_crypto($s, true, STREAM_CRYPTO_METHOD_TLS_CLIENT)</warning>) {
        fwrite($s, $secret);
    }
}

// Mirrored, but a mirrored completion guard runs before the write.
function yodaCompleted($s, string $secret): void
{
    if (!stream_set_blocking($s, false)) { return; }
    if (false !== stream_socket_enable_crypto($s, true, STREAM_CRYPTO_METHOD_TLS_CLIENT)) {
        if (true !== stream_socket_enable_crypto($s, true, STREAM_CRYPTO_METHOD_TLS_CLIENT)) {
            return;
        }
        fwrite($s, $secret);
    }
}

// Mirrored against true: only a finished handshake passes.
function yodaTrue($s, string $secret): void
{
    if (!stream_set_blocking($s, false)) { return; }
    if (true === stream_socket_enable_crypto($s, true, STREAM_CRYPTO_METHOD_TLS_CLIENT)) {
        fwrite($s, $secret);
    }
}
