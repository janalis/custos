<?php
function rotate_list(array $values,int $steps){<warning descr="Rotate a list with two slices: repeated shifts can become O(n) time with O(n) auxiliary space.">for($i=$steps;$i>0;$i--){$first=array_shift($values);$values[]=$first;}</warning>return $values;}
