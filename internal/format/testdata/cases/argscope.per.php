<?php
// presets: per; set: max_arguments_on_line=1, max_arguments_scope=calls|new

#[Route('/home', name: 'home')]
final class A
{
    public function run(): void
    {
        if (isset($a, $b)) {
            unset($a, $b);
        }
        $c = clone($a, [$b]);
        $d = new Foo(
            $a,
            $b,
        );
        $e = new class (
            $a,
            $b,
        ) {};
        $f = sprintf(
            '%s',
            $a,
        );
        $g = $this->call(
            $a,
            $b,
        );
        $h = self::make(
            $a,
            $b,
        );
        $i = new Bar();
    }
}
