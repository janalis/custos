<?php
<warning descr="Use a Secure cookie with SameSite None.">setcookie('sid', 'abc', ['samesite' => 'None', 'secure' => false])</warning>;
<warning descr="Use a Secure cookie with SameSite None.">setcookie('pref', 'dark', ['SameSite' => 'None'])</warning>;
<warning descr="Use a Secure cookie with SameSite None.">setcookie('lang', 'fr', ['SAMESITE' => 'none', 'Secure' => false])</warning>;
// PHP keeps the last spelling of an option.
<warning descr="Use a Secure cookie with SameSite None.">setcookie('mix', 'x', ['secure' => true, 'SameSite' => 'None', 'Secure' => false])</warning>;
