<?php
shell_exec(sprintf('kill %d', $_GET['pid']));
<error descr="Keep untrusted input out of shell command syntax.">shell_exec(sprintf('kill %s', $_GET['pid']))</error>;
