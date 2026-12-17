<?php
<weak_warning descr="Fill or remove this construct: its body block is empty.">foreach</weak_warning> ($queue as $job) {
    // nothing yet
}
<weak_warning descr="Fill or remove this construct: its body block is empty.">while</weak_warning> ($polling) {}
if ($ready) { start(); } <weak_warning descr="Fill or remove this construct: its body block is empty.">else</weak_warning> { }
if ($ready) { ; }
if ($ready) /* why */ { start(); } else /* note */ if ($x) { go(); }
if ($ready):
    start();
else:
    stop();
endif;
switch ($x) {}
try {} catch (Exception $e) {}
