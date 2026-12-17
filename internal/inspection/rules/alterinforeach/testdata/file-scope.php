<?php
foreach (['a.php', 'b.php'] as $moduleFile) {
    require_once __DIR__ . '/' . $moduleFile;
}
unset($moduleFile);

function scoped(array $files) {
    foreach ($files as $file) {
        echo $file;
    }
    unset(<weak_warning descr="Remove this unset(): '$file' is not a reference here.">$file</weak_warning>);
}
