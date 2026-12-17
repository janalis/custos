<?php

class Vault
{
    public function open() {}
    final public function seal() {}
}

class VaultTest
{
    public function testBranches(string $m, array $list)
    {
        $stub = $this->getMockBuilder(Vault::class)->getMock();
        $stub->$m('open');
        $stub->method();
        $stub->method('open', 'extra');
        $stub->method(<<<'NAME'
            open
            NAME);
        $stub->method(<error descr="Do not mock a final method: it cannot be overridden."><<<NAME
        seal
        NAME</error>);
        $stub->method(<error descr="Mock an existing method: the mocked class has no such method."><<<'NAME'
            close
            NAME</error>);
        $stub->method(<error descr="Mock an existing method: the mocked class has no such method."><<<'NAME'
            NAME</error>);

        $plain = $this->getMock();
        $plain->method('anything');

        $spread = $this->getMockBuilder(Vault::class)->setMethods(...$list)->getMock();
        $spread->method(<error descr="Mock an existing method: the mocked class has no such method.">'close'</error>);
        $nonArray = $this->getMockBuilder(Vault::class)->setMethods(null)->getMock();
        $nonArray->method(<error descr="Mock an existing method: the mocked class has no such method.">'close'</error>);
        $noArgs = $this->getMockBuilder()->getMock();
        $noArgs->method('close');
    }
}
