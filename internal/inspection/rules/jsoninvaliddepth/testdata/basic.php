<?php
<error descr="Supply a supported JSON depth.">json_decode('{}', true, 0)</error>;

$topLevelDepth = 0;
<error descr="Supply a supported JSON depth.">json_encode([], 0, $topLevelDepth)</error>;

function unchangedDepth(string $json, array $rows)
{
    $depth = 0;
    $other = 0;
    $other++;
    foreach ($rows as $key => $row) {
        $log = function () use (&$other, $key) {
            return $other;
        };
    }
    try {
        $log();
    } catch (Exception $failure) {
    }
    return <error descr="Supply a supported JSON depth.">json_decode($json, true, $depth)</error>;
}

function incrementedAfterwards(string $json)
{
    $depth = 0;
    $decoded = <error descr="Supply a supported JSON depth.">json_decode($json, true, $depth)</error>;
    $depth++;
    return $decoded;
}

// A closure stepping its own variable of the same name changes nothing here.
function encodeWithLog($payload)
{
    $depth = 0;
    $log = function () {
        $depth = 1;
        $depth++;
    };
    $log();

    return <error descr="Supply a supported JSON depth.">json_encode($payload, 0, $depth)</error>;
}
