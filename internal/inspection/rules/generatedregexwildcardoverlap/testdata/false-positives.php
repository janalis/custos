<?php function safe($parts,$s){preg_replace('/[A-Z](?=[A-Z][a-z])/','x',$s);$p='/';foreach($parts as$x){if(!str_ends_with($p,'.*')){$p.='.*';}}$p.='/';return preg_match($p,$s);}
