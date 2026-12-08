<?php
// The failed-stat guard may name false first.
function yoda() {
$z=new ZipArchive(); $z->open("bundle.zip");
if($z->numFiles>1000){return;}
$total=0;
for($i=0;$i<$z->numFiles;$i++) {
$s=$z->statIndex($i);
if(false===$s){return;}
if($s["size"]<0){return;}
if($s["size"]>20971520-$total){return;}
$total += $s["size"];
}
$z->extractTo("output");
}
// Compared with true, the guard does not reject a failed stat.
function yodaTrue() {
$z=new ZipArchive(); $z->open("bundle.zip");
if($z->numFiles>1000){return;}
$total=0;
for($i=0;$i<$z->numFiles;$i++) {
$s=$z->statIndex($i);
if(true===$s){return;}
if($s["size"]<0){return;}
if($s["size"]>20971520-$total){return;}
$total += $s["size"];
}
<warning descr="Validate ZIP extraction against configured limits.">$z->extractTo("output")</warning>;
}
