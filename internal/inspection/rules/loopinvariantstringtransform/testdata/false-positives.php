<?php
function changing(array $items,string $text) {
 
 foreach($items as $item) { $text='changed'; echo strrev($text); }
}
function observed(array $items,string $text) {
 
 foreach($items as $item) { get_defined_vars(); echo strrev($text); }
}
