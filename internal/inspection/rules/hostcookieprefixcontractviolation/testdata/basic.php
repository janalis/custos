<?php
<warning descr="Set Secure and Path=/ and omit Domain for __Host- cookies.">setcookie("__Host-auth",$token,["secure"=>true,"path"=>"/app"])</warning>;
<warning descr="Set Secure and Path=/ and omit Domain for __Host- cookies.">setcookie("__Host-mixed", $token, ["Secure" => true, "Path" => "/app"])</warning>;
<warning descr="Set Secure and Path=/ and omit Domain for __Host- cookies.">setcookie("__Host-domain", $token, ["SECURE" => true, "PATH" => "/", "Domain" => "example.test"])</warning>;
// A later argument proves the scalar form, whatever the expiry is.
<warning descr="Set Secure and Path=/ and omit Domain for __Host- cookies.">setcookie("__Host-lasting", $token, time() + 3600, "/app", "", true)</warning>;
// PHP keeps the last spelling of an option.
<warning descr="Set Secure and Path=/ and omit Domain for __Host- cookies.">setcookie("__Host-respelled", $token, ["secure" => true, "Path" => "/", "path" => "/app"])</warning>;
