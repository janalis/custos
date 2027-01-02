<?php
function load(): DOMDocument
{
    libxml_use_internal_errors(true);
    $document = new DOMDocument('1.0');
    $document->preserveWhiteSpace = false;
    <warning descr="Disable external entity expansion for request-controlled XML.">$document->loadXML($_POST['xml'], LIBXML_NOENT | LIBXML_DTDLOAD)</warning>;

    return $document;
}

function restricted(): void
{
    libxml_set_external_entity_loader(static fn () => null);
    $document = new DOMDocument();
    $document->loadXML($_POST['xml'], LIBXML_NOENT | LIBXML_DTDLOAD);
}

function replaced(): void
{
    $_POST['xml'] = '<a/>';
    $document = new DOMDocument();
    $document->loadXML($_POST['xml'], LIBXML_NOENT | LIBXML_DTDLOAD);
}
