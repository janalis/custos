<?php
class Collector {
    protected function keyFor($state) {
        foreach ($state['excluded'] as $key) {
            unset($state[$key]);
        }
        return serialize($state);
    }
    public function collect($items) {
        $state = [];
        foreach ($items as $item) {
            $state['errors'][] = $item;
            echo <weak_warning descr="If this helper implementation retains the growing path, avoid repeatedly serializing it.">$this->keyFor($state)</weak_warning>;
        }
    }
}
