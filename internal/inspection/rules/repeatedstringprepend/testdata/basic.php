<?php
function joined(array $fragments) {
    $result = '';
    <warning descr="Join reversed fragments: O(n*(L+1)) repeated prefix copying can become O(n+L) time.">foreach ($fragments as $fragment) {
        $result = $fragment . $result;
    }</warning>
    return $result;
}
