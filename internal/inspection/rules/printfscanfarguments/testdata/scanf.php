<?php
// scanf-only conversions and size modifiers.
sscanf($s, '%i %s%n', $a, $b, $n);
sscanf($s, '%hd', $h);
sscanf($s, '%ld %Lf', $l, $f);
sscanf($s, '%D', $d);
sscanf($s, '%5c%3s', $c, $w);
sscanf($s, '%2$d %1$s', $w, $d);
// A set runs to its closing bracket: `%` and a leading `]` are members.
sscanf($s, '%[^%]%%%s', $x, $y);
sscanf($s, '%[%%]x', $x);
sscanf($s, '%[]a]', $x);
sscanf($s, '%[^]a]', $x);
// Suppressed conversions assign nothing.
sscanf($s, '%*[^,],%d', $d);
sscanf($s, '%*5d%s', $w);
sscanf($s, '%*n');
fscanf($fh, '%i %n', $a, $n);

<error descr="Pass 5 argument(s) in total: the format string requires that many.">sscanf</error>($s, '%i %s%n', $a, $b);
<error descr="Pass 3 argument(s) in total: the format string requires that many.">sscanf</error>($s, '%[^%]', $x, $y);
<error descr="Pass 3 argument(s) in total: the format string requires that many.">sscanf</error>($s, '%*d %hd');
<error descr="Pass 4 argument(s) in total: the format string requires that many.">fscanf</error>($fh, '%2$d %1$s', $w);

// Not part of the scanf grammar: printf flags, precision and conversions.
sscanf($s, <error descr="Fix the format string: it is malformed.">'%-5d'</error>, $d);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%.2f'</error>, $f);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%b'</error>, $d);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%G'</error>, $f);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%lld'</error>, $d);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%*2$d'</error>, $d);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%[a-z'</error>, $w);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%[^'</error>, $w);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%d %'</error>, $d);
sscanf($s, <error descr="Fix the format string: it is malformed.">'%d %5'</error>, $d);
