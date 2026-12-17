<?php
$map = [
    'a' => Codes::Get(),
    <warning descr="Same key and value already present; remove this entry.">'a' => codes::get()</warning>,
];
$other = [
    'b' => $x->Value,
    <warning descr="Use a unique key: this one is already used, so the earlier entry is overwritten.">'b'</warning> => $x->value,
];
