<?php
class CopySource
{
    public $label;
}

function copyPositional(?CopySource $source)
{
    return clone(<warning descr="Check for null before dereferencing: this value may be null.">$source</warning>, ['label' => 'copy']);
}

function copyNamed(?CopySource $source, ?string $label)
{
    return clone(withProperties: ['label' => $label], object: <warning descr="Check for null before dereferencing: this value may be null.">$source</warning>);
}

function copyOverrides(CopySource $source, ?string $label)
{
    return clone($source, ['label' => $label]);
}

function cloneFactory(?CopySource $unused)
{
    return clone(...);
}
