<?php
function different_divisor(array $values) { sort($values); return $values[intdiv(count($values), 3)]; }
function arithmetic_rank(array $values) { sort($values); return $values[count($values) / 2]; }
function retains_sorted(array $values) { sort($values); return $values; }
function explicit_flags(array $values) { sort($values, SORT_NUMERIC); return $values[intdiv(count($values), 2)]; }
