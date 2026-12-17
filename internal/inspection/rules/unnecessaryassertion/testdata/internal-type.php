<?php

namespace Shop;

class Cart {}

abstract class InternalTypeTest
{
    abstract protected function cart(): Cart;
    abstract protected function count(): int;
    abstract protected function items(): array;
    abstract protected function ratio(): float;

    public function testTypes($name)
    {
        $this->assertInternalType('array', $this->cart());
        $this->assertInternalType('string', $this->count());
        $this->assertInternalType('no-such-type', $this->count());
        $this->assertInternalType($name, $this->count());
        $this->assertInternalType('int', $this->items());
        <weak_warning descr="Remove this assertion: the declared return type already guarantees it.">$this->assertInternalType('object', $this->cart())</weak_warning>;
        <weak_warning descr="Remove this assertion: the declared return type already guarantees it.">$this->assertInternalType('integer', $this->count())</weak_warning>;
        <weak_warning descr="Remove this assertion: the declared return type already guarantees it.">$this->assertInternalType('numeric', $this->count())</weak_warning>;
        <weak_warning descr="Remove this assertion: the declared return type already guarantees it.">$this->assertInternalType('array', $this->items())</weak_warning>;
        <weak_warning descr="Remove this assertion: the declared return type already guarantees it.">$this->assertInternalType('iterable', $this->items())</weak_warning>;
        <weak_warning descr="Remove this assertion: the declared return type already guarantees it.">$this->assertInternalType("double", $this->ratio())</weak_warning>;
        <weak_warning descr="Remove this assertion: the declared return type already guarantees it.">$this->assertInternalType('scalar', $this->ratio())</weak_warning>;
    }
}
