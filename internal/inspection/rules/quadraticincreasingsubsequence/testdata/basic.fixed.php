<?php
function increasingLength(array $values) {
$__custosLIS47_0Count = \count($values);
$__custosLIS47_0Ok = $__custosLIS47_0Count < \PHP_INT_MAX;
$__custosLIS47_0Ordinal = 0;
if ($__custosLIS47_0Ok) {
    foreach ($values as $__custosLIS47_0Key => $__custosLIS47_0Value) {
        if ($__custosLIS47_0Key !== $__custosLIS47_0Ordinal || !\is_int($__custosLIS47_0Value) || \ReflectionReference::fromArrayElement($values, $__custosLIS47_0Key) !== null) {$__custosLIS47_0Ok = false; break;}
        $__custosLIS47_0Ordinal++;
    }
    unset($__custosLIS47_0Key, $__custosLIS47_0Value);
}
if ($__custosLIS47_0Ok) {
    $__custosLIS47_0Tails = array();
    $__custosLIS47_0Length = 0;
    foreach ($values as $__custosLIS47_0Value) {
        $__custosLIS47_0Left = 0;
        $__custosLIS47_0Right = $__custosLIS47_0Length;
        while ($__custosLIS47_0Left < $__custosLIS47_0Right) {
            $__custosLIS47_0Middle = $__custosLIS47_0Left + \intdiv($__custosLIS47_0Right - $__custosLIS47_0Left, 2);
            if ($__custosLIS47_0Tails[$__custosLIS47_0Middle] < $__custosLIS47_0Value) {$__custosLIS47_0Left = $__custosLIS47_0Middle + 1;} else {$__custosLIS47_0Right = $__custosLIS47_0Middle;}
        }
        $__custosLIS47_0Tails[$__custosLIS47_0Left] = $__custosLIS47_0Value;
        if ($__custosLIS47_0Left === $__custosLIS47_0Length) {$__custosLIS47_0Length++;}
    }
    $best = $__custosLIS47_0Length;
    unset($__custosLIS47_0Count, $__custosLIS47_0Ordinal, $__custosLIS47_0Key, $__custosLIS47_0Value, $__custosLIS47_0Ok, $__custosLIS47_0Tails, $__custosLIS47_0Length, $__custosLIS47_0Left, $__custosLIS47_0Right, $__custosLIS47_0Middle);
    return $best;
}
unset($__custosLIS47_0Count, $__custosLIS47_0Ordinal, $__custosLIS47_0Key, $__custosLIS47_0Value, $__custosLIS47_0Ok, $__custosLIS47_0Tails, $__custosLIS47_0Length, $__custosLIS47_0Left, $__custosLIS47_0Right, $__custosLIS47_0Middle);

    $size = count($values);
    $lengths = array_fill(0, $size, 1);
    $best = 0;
    for ($i = 0; $i < $size; $i++) {
        for ($j = 0; $j < $i; $j++) {
            if ($values[$j] < $values[$i] && $lengths[$j] + 1 > $lengths[$i]) {
                $lengths[$i] = $lengths[$j] + 1;
            }
        }
        if ($lengths[$i] > $best) {
            $best = $lengths[$i];
        }
    }
    return $best;

}
