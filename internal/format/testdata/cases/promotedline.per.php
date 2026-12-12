<?php
// presets: per; set: promoted_parameter_line=true

final class A
{
    public function __construct(
        private Clock $clock,
        Repo $repo,
    ) {}
}

final class B
{
    public function __construct(Clock $clock, Repo $repo) {}

    public function run(int $a, int $b): void {}
}

final class C
{
    public function __construct(
        #[Inject]
        public readonly Clock $clock,
        array $options = [1, 2],
    ) {}
}

final class D
{
    public function __construct(
        protected(set) string $name,
    ) {}
}

final class E
{
    public function __construct(Visibility $v = Visibility::Private, $b = self::READONLY) {}

    public function run(Visibility $v = Visibility::Public, $b = self::PROTECTED): void {}
}

final class F
{
    public function __construct(
        final string $x,
        int $y,
    ) {}
}
