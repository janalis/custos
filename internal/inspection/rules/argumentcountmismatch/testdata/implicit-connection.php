<?php
function quote_all(string $name, string $data)
{
    pg_escape_string($name); // the last connection opened, deprecated since PHP 8.1
    pg_escape_literal($name);
    pg_escape_identifier($name);
    pg_escape_bytea($data);
    pg_set_client_encoding('UTF8');
    pg_parameter_status('server_version');
    pg_put_line("\\.\n");
    <error descr="Pass the required arguments $connection, $table_name, $values.">pg_insert()</error>;
}
