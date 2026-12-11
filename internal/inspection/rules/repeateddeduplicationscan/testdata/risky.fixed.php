<?php function uniqueValues(array $values) {
    $__custosInts = \array_filter($values, '\is_int') === $values;
    if ($__custosInts || \array_filter($values, '\is_string') === $values) {
        $__custosResult = \array_keys(\array_flip($values));

        return $__custosInts ? $__custosResult : \array_map('\strval', $__custosResult);
    }
    $result=[]; foreach($values as $value) { if(!in_array($value,$result,true)) { $result[]=$value; } } return $result; }
