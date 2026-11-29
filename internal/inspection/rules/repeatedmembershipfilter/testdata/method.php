<?php
class ValueSelector {
    public function matching(array $items, array $hay) {
        $out = [];
        foreach ($items as $key => $item) {
            if (<warning descr="Index membership once: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space; preserve left duplicates and first-to-last order.">in_array($item, $hay, true)</warning>) {
                $out[] = $item;
            }
            $last = $key;
        }
        return [$out, $last ?? null, $item ?? null];
    }
}
