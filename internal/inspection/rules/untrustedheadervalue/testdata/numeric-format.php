<?php
header(sprintf('X-Page: %d', $_GET['page']));
<error descr="Reject line breaks and validate this header value.">header(sprintf('X-Page: %s', $_GET['page']))</error>;
