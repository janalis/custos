<?php
function different_offset(array $values) { sort($values); return array_slice($values, 1, 3); }
function negative_count(array $values) { sort($values); return array_slice($values, 0, -3); }
function retains_sorted(array $values) { sort($values); return $values; }
function explicit_flags(array $values) { sort($values, SORT_NUMERIC); return array_slice($values, 0, 3); }
