<?php
class Sep { public static function chars() { return '-'; } }
function title($s) {
    return ucwords(<weak_warning descr="Remove the inner 'ucwords(...)' call: it has no effect here.">ucwords($s, Sep::chars())</weak_warning>, SEP::Chars());
}
