<?php
class Report
{
    const ROW = '%s: %d%%';
    public static $line = '%-10s|%5.1f';
    private $head = '%%title%% %s';

    public function render($fh, $name, $total, $raw)
    {
        $fmt = '%%%s=%x';
        echo <error descr="Pass 3 argument(s) in total: the format string requires that many.">sprintf</error>($fmt, $name);
        <error descr="Pass 4 argument(s) in total: the format string requires that many.">fprintf</error>($fh, self::ROW, $name, $total, $raw);
        echo <error descr="Pass 3 argument(s) in total: the format string requires that many.">sprintf</error>(self::$line, $name);
        echo <error descr="Pass 2 argument(s) in total: the format string requires that many.">sprintf</error>($this->head);
        echo sprintf(<error descr="Fix the format string: it is malformed.">'50 %, total %s'</error>, $name);
        <error descr="Pass 4 argument(s) in total: the format string requires that many.">sscanf</error>($raw, '%d-%d', $a);
        <error descr="Pass 2 argument(s) in total: the format string requires that many.">printf</error>('%s');
    }
}

function scan_bare($raw)
{
    if (<error descr="Pass 3 argument(s) in total: the format string requires that many.">sscanf</error>($raw, '%d')) {
        return 1;
    }
    return 0;
}

function scan_conditions($raw)
{
    if (!<error descr="Pass 3 argument(s) in total: the format string requires that many.">sscanf</error>($raw, '%d') || <error descr="Pass 3 argument(s) in total: the format string requires that many.">sscanf</error>($raw, '%x')) {
        return 1;
    }
    return 0;
}

final class FixedDict
{
    public $dropIndex = 'DROP INDEX %s';

    public function drop($idx, $table)
    {
        return <error descr="Pass 2 argument(s) in total: the format string requires that many.">sprintf</error>($this->dropIndex, $idx, $table);
    }
}
