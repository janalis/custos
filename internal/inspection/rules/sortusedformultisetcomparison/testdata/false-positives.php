<?php
function oppositeDirections(array $left, array $right) {
    sort($left);
    rsort($right);
    return $left === $right;
}
function looseComparison(array $left, array $right) {
    sort($left);
    sort($right);
    return $left == $right;
}
