<?php
echo '<b>' . sprintf('%ld', $_GET['count']) . '</b>';
echo '<b>' . <error descr="Escape untrusted text for its HTML output context.">sprintf('%h', $_GET['price'])</error> . '</b>'; // no such conversion yet
