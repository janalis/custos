<?php
function changing(array $items) {
 $data=[1,2];
 foreach($items as $item) { $data[]=$item; echo array_keys($data); }
}
function observed(array $items) {
 $data=[1,2];
 foreach($items as $item) { get_defined_vars(); echo array_keys($data); }
}
