<?php
strncmp('ab', $s, <error descr="Use length 2: 3 does not match the 2-character literal.">3</error>);
strncmp('ab', 'abcd', <error descr="Use length 4: 2 does not match the 4-character literal.">2</error>);
strncmp($s, 'é', <error descr="Use length 2: 1 does not match the 2-character literal.">1</error>);
