<?php
// With PossiblyNullAccess and PossiblyNullArgument enabled, the dereferences
// they report are not reported again here; the others still are.
class Node
{
    public $value;
    public function next(): ?Node { return null; }
    public function take(Node $n) {}

    public function walk(?Node $head, ?Node $tail, ?Node $copy)
    {
        <warning descr="Check this value for null before the access: it is Node|null.">$head</warning>->value = 1;
        $this->take(<warning descr="Check this value for null before passing it to $n of Node::take(): it is Node|null.">$tail</warning>);
        $x = clone <warning descr="Check for null before dereferencing: this value may be null.">$copy</warning>;
        <warning descr="Check this value for null before the access: it is Node|null.">$this->next()</warning>->next();
    }

    // A suppression of either rule silences the dereference.
    public function suppressed(?Node $a, ?Node $b, ?Node $c)
    {
        /** @noinspection NullPointerExceptionInspection */
        $a->value = 1;
        // @noinspection NullPointerException
        $this->take($c);
        // @noinspection PossiblyNullAccess
        $b->value = 1;
        <warning descr="Check this value for null before the access: it is Node|null.">$b</warning>->value = 2;
    }

    /** @return Node|null */
    public function documented() { return null; }

    public function chain()
    {
        $this->documented()<warning descr="Check for null before dereferencing: this value may be null.">-></warning>next();
        $d = $this->documented();
        $this->take(<warning descr="Check for null before dereferencing: this value may be null.">$d</warning>);
    }
}
