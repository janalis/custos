<?php
$f=new Fiber(fn()=>1); <error descr="Start the fiber before resuming it.">$f->resume()</error>;
