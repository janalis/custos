<?php
const PRICE = '<i>%.2f</i> EUR';
echo sprintf('<b>%ld</b> %h', $_GET['count'], $_GET['price']);
echo '<b>' . sprintf("%'*10d", $_GET['count']) . '</b>';
echo sprintf(PRICE, $_GET['price']);
echo '<b>' . <error descr="Escape untrusted text for its HTML output context.">sprintf("%'*10s", $_GET['count'])</error> . '</b>';
