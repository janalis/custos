<?php
function distinctLength(string $text) {
    $__custosCount = \strlen($text);
    $__custosLast = \array_fill(0, 256, -1);
    $__custosLeft = 0;
    $best = 0;
    for ($__custosPosition = 0; $__custosPosition < $__custosCount; ++$__custosPosition) {
        $__custosByte = \ord($text[$__custosPosition]);
        if ($__custosLast[$__custosByte] >= $__custosLeft) {
            $__custosLeft = $__custosLast[$__custosByte] + 1;
        }
        $__custosLast[$__custosByte] = $__custosPosition;
        $__custosLength = $__custosPosition - $__custosLeft + 1;
        if ($__custosLength > $best) {
            $best = $__custosLength;
        }
    }

    return $best;
}
