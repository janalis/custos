<?php
// presets: per symfony; set: max_array_items_on_line=1, max_arguments_on_line=2, max_parameters_on_line=1, max_match_arms_on_line=1, join_fitting_lists=true

#[Route(
    '/home',
    name: 'home',
    methods: ['GET'],
)]
final class A
{
    public function __construct(private Clock $clock) {}

    public function plain(
        int $a,
        int $b,
    ): array {
        $x = [
            'a' => 1,
            'b' => [
                1,
                2,
            ],
        ];
        $y = [1];
        [$p, $q] = f();
        list($r, $s) = f();
        $z = [1, /* two */ 2];
        $w = [
            1,
            2,
        ];
        $f = fn($a, $b) => $a + $b;
        $g = fn &($a, $b) => $a;
        $h = function (
            $a,
            $b,
        ) use ($x, $y) {
            return h($a, $b);
        };
        $m = match ($a) {
            1, 2 => 'x',
            default => 'y',
        };
        $n = match ($a) { default => 'y' };
        isset(
            $a,
            $b,
            $c,
        );
        $k = strlen(...);
        $o = new class (
            $a,
            $b,
            $c,
        ) {};
        throw new LogicException(sprintf(
            '%s %s',
            $a,
            $b,
        ));
    }
}
