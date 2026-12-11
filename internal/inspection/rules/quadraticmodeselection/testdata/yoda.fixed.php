<?php function mode(array $values) {
    $__custosModeInts = \array_filter($values, '\is_int') === $values;
    if ($values !== [] && ($__custosModeInts || \array_filter($values, '\is_string') === $values)) {
        $__custosModeCounts = \array_count_values($values);
        $__custosModeWinner = \array_search(\max($__custosModeCounts), $__custosModeCounts, true);

        return $__custosModeInts ? $__custosModeWinner : (string) $__custosModeWinner;
    }
    $maximum=0; $winner=null; foreach($values as $query) { $rank=0; foreach($values as $value) { if($query===$value) { $rank++; } } if($rank>$maximum){$maximum=$rank;$winner=$query;} } return $winner; }
function looseMode(array $values) { $maximum = 0; $winner = null; foreach ($values as $query) { $rank = 0; foreach ($values as $value) { if ($query == $value) { $rank++; } } if ($rank > $maximum) { $maximum = $rank; $winner = $query; } } return $winner; }
function sameMode(array $values) { $maximum = 0; $winner = null; foreach ($values as $query) { $rank = 0; foreach ($values as $value) { if ($query === $query) { $rank++; } } if ($rank > $maximum) { $maximum = $rank; $winner = $query; } } return $winner; }
