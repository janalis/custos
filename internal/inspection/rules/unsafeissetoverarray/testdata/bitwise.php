<?php
class Flags {
    public ?int $limit = null;

    public function mask(int $bits, string $label) {
        $a = <weak_warning descr="Compare with null instead: '$this->limit !== null'.">isset($this->limit)</weak_warning> | $bits;
        $b = $label . <weak_warning descr="Compare with null instead: '$this->limit !== null'.">isset($this->limit)</weak_warning>;
        $c = <weak_warning descr="Compare with null instead: '$this->limit !== null'.">isset($this->limit)</weak_warning> && $bits;
        $d = !<weak_warning descr="Compare with null instead: '$this->limit !== null'.">isset($this->limit)</weak_warning>;
        return [$a, $b, $c, $d];
    }
}
