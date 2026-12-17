<?php
class Flags {
    public ?int $limit = null;

    public function mask(int $bits, string $label) {
        $a = $this->limit !== null | $bits;
        $b = $label . ($this->limit !== null);
        $c = $this->limit !== null && $bits;
        $d = !($this->limit !== null);
        return [$a, $b, $c, $d];
    }
}
