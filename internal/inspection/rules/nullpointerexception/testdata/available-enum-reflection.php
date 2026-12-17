<?php
function reflectedName(string $type): string
{
    return (new ReflectionEnum($type))->getBackingType()<warning descr="Check for null before dereferencing: this value may be null.">-></warning>getName();
}
