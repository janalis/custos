<?php
function write(): void
{
    $writer = new XMLWriter();
    $writer->openMemory();
    <warning descr="Write untrusted XML content as escaped text.">$writer->writeRaw($_POST['caption'])</warning>;
}
