<?php
class Node
{
    public $value;
    public function next(): ?Node { return null; }
    public function take(Node $n) {}
    public function walk(?Node $head, Node $tail = null, ?int $count = null, Node $plain, $loose = null)
    {
        <warning descr="Check for null before dereferencing: this value may be null.">$head</warning>->value = 1;
        <warning descr="Check for null before dereferencing: this value may be null.">$head</warning>();
        if ($head === null) {
            return;
        }
        $head->value = 2;

        $x = clone <warning descr="Check for null before dereferencing: this value may be null.">$tail</warning>;
        $this->take($tail); // clone already threw on null
        echo $tail->value ?? 'none';
        if (isset($tail->value['a'])) {}
        if ($tail) {
            $tail->value = 3;
        }
        $plain->value = 4;
        $loose->value = 5;
        $count++;
    }

    public function chain()
    {
        $this->next()<warning descr="Check for null before dereferencing: this value may be null.">-></warning>next();
        if ($this->next() != null) {
            $this->next()->next();
        }
        $n = $this->next();
        <warning descr="Check for null before dereferencing: this value may be null.">$n</warning>->next();
        $n['k']; // the call above already threw on null
        $n = new Node();
        $n->value = 0;

        /** @var Node $m */
        $m = $this->next();
        $m->value = 1;

        $cursor = $this->next();
        while ($cursor !== null) {
            $cursor = $cursor->next();
        }

        $probe = $this->next();
        <warning descr="Check for null before dereferencing: this value may be null.">$probe</warning>->value = 1;
        $probe = <warning descr="Check for null before dereferencing: this value may be null.">$probe</warning>->next();

        $f = function () {
            return $this->next()<warning descr="Check for null before dereferencing: this value may be null.">-></warning>next();
        };
    }

    public function refill(Node $left = null, ?Node $right, Node $up = null)
    {
        $left = $left ?: null;
        <warning descr="Check for null before dereferencing: this value may be null.">$left</warning>->value = 1;

        $right = $right ?? null;
        <warning descr="Check for null before dereferencing: this value may be null.">$right</warning>->next();

        $up = <warning descr="Check for null before dereferencing: this value may be null.">$up</warning>->next();
    }

    /** @param Node[] $list */
    public function rewind(array $list)
    {
        foreach ($list as $item) {
            $item = $item->next();
            <warning descr="Check for null before dereferencing: this value may be null.">$item</warning>->value = 1;
        }
    }

    public function casing(?Node $a, ?Node $b)
    {
        self::AssertNotNull($a);
        Verify::that($b)->NotNull();
        return [$a->value, $b->value];
    }
}

function visit(?Node $item) {
    \Assert\Assertion::notNull($item);
    return $item->value;
}

function deref(Node|null $item) {
    return <warning descr="Check for null before dereferencing: this value may be null.">$item</warning>->value;
}

class Shelf
{
    public function maybe(): ?Shelf { return null; }
    public function items(): array { return []; }
    public function find(int $id): ?Shelf { return null; }
    public function first(int $id)
    {
        return $this->find($id)?->maybe()<warning descr="Check for null before dereferencing: this value may be null.">-></warning>items();
    }
}
