<?php
// Guards only the inferred type of the result proves.
function typeName(string $rules, string $text): int { $s = transliterator_transliterate($rules, $text); if (gettype($s) !== 'string') { return 0; } return strlen($s); }
function eitherTest(string $rules, string $text): int { $s = transliterator_transliterate($rules, $text); return (($text !== '' && $s !== false) || is_string($s)) ? strlen($s) : 0; }
