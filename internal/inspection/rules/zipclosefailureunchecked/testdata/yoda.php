<?php
// The true constant may be written first.
function yoda($p)
{
    $z = new ZipArchive();
    if (true !== $z->open($p, ZipArchive::CREATE)) {
        return false;
    }
    $z->addFromString("a.txt", "a");
    <warning descr="Check archive finalization before returning success.">$z->close()</warning>;
    return true;
}

function yodaAddFile($p)
{
    $z = new ZipArchive();
    if (true !== ($z->open($p))) {
        return false;
    }
    $z->addFile($p);
    <warning descr="Check archive finalization before returning success.">$z->close()</warning>;
    return true;
}

// Mirrored, but the close result is returned.
function yodaReturned($p)
{
    $z = new ZipArchive();
    if (true !== $z->open($p, ZipArchive::CREATE)) {
        return false;
    }
    $z->addFromString("a.txt", "a");
    return $z->close();
}

// Mirrored against false: the guard does not prove a successful open.
function yodaFalse($p)
{
    $z = new ZipArchive();
    if (false !== $z->open($p)) {
        return false;
    }
    $z->addFile($p);
    $z->close();
    return true;
}
