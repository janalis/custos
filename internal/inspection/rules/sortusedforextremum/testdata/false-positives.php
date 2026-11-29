<?php
function keeps_sorted(array $values) { sort($values); return $values; }
function preserves_keys(array $values) { asort($values); return $values[0]; }
function different_index(array $values) { sort($values); return $values[1]; }
function explicit_flags(array $values) { sort($values, SORT_NUMERIC); return $values[0]; }
