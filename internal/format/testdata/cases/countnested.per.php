<?php
// presets: per drupal; set: max_arguments_on_line=1, max_parameters_on_line=1, max_match_arms_on_line=1

$o = [$k, f(
    $a,
    $b,
)];
$k = match (true) { $a ? fn() => 1 : 2, 3 => 1 };
$l = match (true) {
    fn() => fn() => 1, 2 => 3,
    default => 4,
};

final class A
{
    public function fn(
        int $a,
        int $b,
    ) {}
}
