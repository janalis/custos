<?php
class <warning descr="Name the file after the class: autoloading may fail otherwise.">Widget</warning>
{
}


$factory = function () {
    return new class extends Widget {
        public function __construct() { new Widget(); }
    };
};
$name = Widget::class;
$other = new Gadget();
Gadget::make();
