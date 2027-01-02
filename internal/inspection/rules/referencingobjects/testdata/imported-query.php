<?php
function query(stdClass &$filter, $query)
{
    parse_str($query); // may replace $filter
}
